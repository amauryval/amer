package api

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	wantedObject = "object"
	typesPrefix  = "types["
	// readingsEach is how many readings of the data files one caller has at once, which wait for those
	// of nobody else but beyond readingsAtOnce.
	readingsEach   = 2
	readingsAtOnce = 8
)

// DataFiles reads a file as a table, and tells whether columns may be corrected.
type DataFiles interface {
	Columns(ctx context.Context, src datafile.Source, tried map[string]schema.Type) (datafile.Table, error)
	Rows(ctx context.Context, src datafile.Source, params url.Values) (datafile.Page, error)
	CheckCorrections(ctx context.Context, src datafile.Source, names []string) error
}

func (s *server) dataFileRoutes() []Route {
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/files/{id}/columns", Access: AccessRules, handle: s.fileColumns},
		{Method: http.MethodGet, Pattern: "/api/files/{id}/rows", Access: AccessRules, handle: s.fileRows},
		{Method: http.MethodGet, Pattern: "/api/files/{id}/rows/{row}", Access: AccessRules, handle: s.fileRow},
		{Method: http.MethodGet, Pattern: fileExtentPattern, Access: AccessRules,
			handle: s.tileLimited(s.readFileTileSet)},
		{Method: http.MethodGet, Pattern: fileTilePattern, Access: AccessRules, handle: s.tileLimited(s.readFileTile)},
	}
}

// fileColumns serves the columns of a CSV or of a Parquet.
//
//	@Summary		The columns of a data file and the number of its rows
//	@Description	The file is a CSV, a Parquet or a GeoParquet. types[<column>]=<type> answers as if the type of a column of
//	@Description	a CSV were corrected, with refused, the number of its values that would be lost.
//	@Tags			amer
//	@Param			id				path	string	true	"File id"
//	@Param			types[column]	query	string	false	"Type tried: text, integer, decimal, boolean, date or instant"
//	@Param			as				query	string	false	"Answer as to visitor, user or admin"
//	@Produce		json
//	@Success		200	{object}	datafile.Table
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		422	{object}	Problem
//	@Failure		429	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@Failure		507	{object}	Problem
//	@x-access		"rules"
//	@Router			/files/{id}/columns [get]
func (s *server) fileColumns(w http.ResponseWriter, r *http.Request) {
	var p problems
	params, who, err := p.dataRequest(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	tried := p.tried(params)
	if err := p.err(); err != nil {
		s.fail(w, r, err)
		return
	}
	src, err := s.dataSource(r, who)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	table, err := reading(r, s, func(ctx context.Context) (datafile.Table, error) {
		return s.dataFiles.Columns(ctx, src, tried)
	})
	if err != nil {
		s.fail(w, r, s.contentGone(r, src, err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, table)
}

// fileRows serves a page of the rows of a CSV or of a Parquet.
//
//	@Summary		A page of the rows of a data file
//	@Description	It takes the filters, the sort and the pages of a list of records, on the columns of the file; a geometry
//	@Description	takes bbox, in the projection of the file, and null. Without a sort the rows come in the order of the file.
//	@Tags			amer
//	@Param			id		path	string	true	"File id"
//	@Param			limit	query	int		false	"Size of the page"
//	@Param			sort	query	string	false	"Columns to sort by"
//	@Param			cursor	query	string	false	"The page to read"
//	@Param			as		query	string	false	"Answer as to visitor, user or admin"
//	@Produce		json
//	@Success		200	{object}	datafile.Page
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		422	{object}	Problem
//	@Failure		429	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@Failure		507	{object}	Problem
//	@x-access		"rules"
//	@Router			/files/{id}/rows [get]
func (s *server) fileRows(w http.ResponseWriter, r *http.Request) {
	var p problems
	params, who, err := p.dataRequest(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	src, err := s.dataSource(r, who)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page, err := reading(r, s, func(ctx context.Context) (datafile.Page, error) {
		return s.dataFiles.Rows(ctx, src, params)
	})
	if err != nil {
		s.fail(w, r, s.contentGone(r, src, err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, page)
}

// reading reads a data file in one of the places of who asks, given back before the answer is sent.
func reading[T any](r *http.Request, s *server, read func(context.Context) (T, error)) (T, error) {
	release, err := s.readings.Take(r.Context(), s.asker(r))
	if err != nil {
		var none T
		return none, err
	}
	defer release()
	return read(r.Context())
}

// dataRequest reads the query and whose answer it asks.
func (p *problems) dataRequest(r *http.Request) (url.Values, rules.Who, error) {
	params, err := queryParams(r)
	if err != nil {
		return nil, rules.Who{}, err
	}
	as := p.asParam(params)
	if err := p.err(); err != nil {
		return nil, rules.Who{}, err
	}
	who, err := readsAs(r, as)
	return params, who, err
}

// tried reads the types a request of the columns tries, every other parameter but as being refused.
func (p *problems) tried(params url.Values) map[string]schema.Type {
	tried := map[string]schema.Type{}
	for _, param := range slices.Sorted(maps.Keys(params)) {
		name, typed := strings.CutPrefix(param, typesPrefix)
		name, closed := strings.CutSuffix(name, "]")
		switch {
		case param == rules.ParamAs:
		case !typed || !closed:
			p.Unknown(param)
		default:
			text, _ := p.single(params, param)
			tried[name] = p.correctedType(param, text)
		}
	}
	return tried
}

// correctedType reads a type a column may be given.
func (p *problems) correctedType(path, text string) schema.Type {
	typ := schema.Type(text)
	if !slices.Contains(datafile.CorrectedTypes(), typ) {
		p.Add(path, schema.CodeValues, map[string]any{keyValues: datafile.CorrectedTypes()})
	}
	return typ
}

// corrections reads the columns of a change of a file: a type, or null, by column.
func (p *problems) corrections(body map[string]any) map[string]*schema.Type {
	given := bodyValue[map[string]any](p, body, schema.FileColumns, wantedObject)
	if given == nil {
		return nil
	}
	if len(*given) == 0 {
		p.Add(schema.FileColumns, schema.CodeRequired, nil)
	}
	corrections := map[string]*schema.Type{}
	for _, name := range slices.Sorted(maps.Keys(*given)) {
		path := schema.FileColumns + "." + name
		switch value := (*given)[name].(type) {
		case nil:
			corrections[name] = nil
		case string:
			typ := p.correctedType(path, value)
			corrections[name] = &typ
		default:
			p.wrongType(path, wantedString)
		}
	}
	return corrections
}

// dataSource finds the file of the request, as who may open it, and what reads it.
func (s *server) dataSource(r *http.Request, who rules.Who) (datafile.Source, error) {
	found, err := s.files.FindFile(r.Context(), r.PathValue("id"), who)
	if err != nil {
		return datafile.Source{}, err
	}
	return datafile.SourceOf(found), nil
}

// contentGone answers not_found for a content that has disappeared from the disk, and says which.
func (s *server) contentGone(r *http.Request, src datafile.Source, err error) error {
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	s.logFailure(r, slog.LevelError, "the content of a file is gone", err, "file", r.PathValue("id"),
		"content", src.Content)
	return store.ErrNotFound
}

// checkColumns refuses to correct what is no column of the CSV the request changes.
func (s *server) checkColumns(r *http.Request, by rules.Who, corrections map[string]*schema.Type) error {
	src, err := s.dataSource(r, by)
	if err != nil {
		return err
	}
	err = s.dataFiles.CheckCorrections(r.Context(), src, slices.Sorted(maps.Keys(corrections)))
	return s.contentGone(r, src, err)
}
