package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/amauryval/amer/internal/export"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	exportPattern = "/table/{table}/export"
	// exportsAtOnce is how many files are received at once, few of them by one address so that a slow
	// one holds back nobody else, and exportRetry what the others are told to wait.
	exportsAtOnce = 20
	// parquetsAtOnce is how many Parquet files are made at once, each having its memory.
	parquetsAtOnce = 2
	exportRetry    = 10 * time.Second
	// exportLasts bounds the read held on the database, whose journal grows meanwhile.
	exportLasts = 15 * time.Minute
)

// Exports reads a whole table, as who asks may read it.
type Exports interface {
	Export(ctx context.Context, table string, who rules.Who, params url.Values,
		fn func(context.Context, store.Export) error) error
}

// ParquetMaker makes the Parquet files.
type ParquetMaker interface {
	Check(ctx context.Context, sheet *export.Sheet) error
	Make(ctx context.Context, sheet *export.Sheet, rows export.Rows) (*export.File, error)
}

// exportAsked is a request of export, params being what the list of the table takes of it.
type exportAsked struct {
	format   export.Format
	geometry string
	csv      export.CSVOptions
	params   url.Values
}

// exportRoutesUnder are the routes of the exports, those of /api or of its versions.
func (s *server) exportRoutesUnder(base string) []Route {
	// The address is that of a record too, which answers its other methods.
	return []Route{{Method: http.MethodGet, Pattern: base + exportPattern, Access: AccessRules,
		sharesAddress: true, handle: s.exportLimited(s.exportTable)}}
}

// exportTable serves a whole table in one file.
//
//	@Summary		A whole table in one file
//	@Description	The records and the fields the caller reads in the list of the table, whose filters, search and sort
//	@Description	it takes, as CSV, GeoJSON or Parquet, read under one state of the database. An answer cut short is a
//	@Description	failure. HEAD checks the same request and makes nothing. Also served under a version and a named API,
//	@Description	by their names. It has its own limit of requests, and an address receives five at once.
//	@Tags			amer
//	@Produce		text/csv
//	@Produce		application/geo+json
//	@Produce		application/vnd.apache.parquet
//	@Param			table		path		string	true	"table"
//	@Param			format		query		string	true	"csv, geojson or parquet"
//	@Param			fields		query		string	false	"fields of the file, separated by commas"
//	@Param			geometry	query		string	false	"geometry of a GeoJSON, when there are several"
//	@Param			srid		query		int		false	"EPSG code of the geometries"
//	@Param			raw			query		bool	false	"CSV: leave the texts a spreadsheet would run as they are"
//	@Param			separator	query		string	false	"CSV: comma, or semicolon, decimals then having a comma"
//	@Param			sort		query		string	false	"sort of the list"
//	@Param			search		query		string	false	"words looked for"
//	@Param			search_in	query		string	false	"texts they are looked for in"
//	@Param			as			query		string	false	"whose answer: admin, user or visitor"
//	@Success		200			{file}		file
//	@Failure		400			{object}	Problem
//	@Failure		401			{object}	Problem
//	@Failure		403			{object}	Problem
//	@Failure		404			{object}	Problem
//	@Failure		405			{object}	Problem
//	@Failure		422			{object}	Problem
//	@Failure		429			{object}	Problem
//	@Failure		500			{object}	Problem
//	@Failure		503			{object}	Problem
//	@Failure		507			{object}	Problem
//	@x-access		"rules"
//	@Router			/table/{table}/export [get]
func (s *server) exportTable(w http.ResponseWriter, r *http.Request) {
	asked, who, err := exportRequest(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	release, free := s.exportPlace(r)
	if !free {
		s.failLimited(w, r, exportRetry)
		return
	}
	defer release()
	until := time.Now().Add(exportLasts)
	ctx, cancel := context.WithDeadline(r.Context(), until)
	defer cancel()
	answer := newDownload(w, until, func(header http.Header) {
		describeExport(header, r.PathValue("table"), asked.format)
	})
	// Cut by Amer before the server closes the connection, which an old protocol takes for the end.
	defer context.AfterFunc(s.lifetime, func() {
		cancel()
		answer.interrupt()
	})()
	if err := s.export(ctx, r, who, asked, answer); err != nil {
		s.failExport(w, r, answer, err)
		return
	}
	answer.end()
}

// failExport answers the problem of an export nothing was sent of, and cuts the others.
func (s *server) failExport(w http.ResponseWriter, r *http.Request, answer *download, err error) {
	if answer.begun {
		s.logFailure(r, slog.LevelWarn, "export cut", err)
		cut(w, r)
		return
	}
	if s.lifetime.Err() != nil {
		answer.resume()
		err = errors.Join(store.ErrClosed, err)
	}
	s.fail(w, r, err)
}

// exportPlace holds one of the places of the exports until release is called, a HEAD holding none. The
// administrator has a place apart, which no visitor takes.
func (s *server) exportPlace(r *http.Request) (release func(), free bool) {
	places, leave := s.exporting, func() {}
	if caller, err := identify(r); err == nil && caller.Administrator {
		places = s.exportingAdmin
	} else if leave, free = s.limits.Receiving(s.limits.Visitor(r)); !free {
		return nil, false
	}
	select {
	case places <- struct{}{}:
	default:
		leave()
		return nil, false
	}
	release = func() { <-places; leave() }
	if r.Method == http.MethodHead {
		release()
		release = func() {}
	}
	return release, true
}

// export checks the request then writes its file, a HEAD stopping once checked.
func (s *server) export(ctx context.Context, r *http.Request, who rules.Who, asked exportAsked,
	answer *download,
) error {
	var made *export.File
	defer func() {
		if made != nil {
			if err := made.Close(); err != nil {
				s.logFailure(r, slog.LevelWarn, "remove an export", err)
			}
		}
	}()
	err := s.exportsOf(r, asked.params[rules.ParamAs]).Export(ctx, r.PathValue("table"), who, asked.params,
		func(ctx context.Context, read store.Export) error {
			sheet, err := s.sheet(ctx, r, who, asked, read.Query)
			if err != nil {
				return err
			}
			if r.Method == http.MethodHead {
				if !who.Administrator || r.Header.Get("Prefer") != "count=exact" {
					return nil
				}
				n, err := read.Count(ctx)
				if err == nil {
					answer.w.Header().Set("X-Total-Count", strconv.FormatInt(n, 10))
				}
				return err
			}
			rows := export.Rows(read.Each)
			switch asked.format {
			case export.CSV:
				return sheet.WriteCSV(ctx, answer, rows, asked.csv)
			case export.GeoJSON:
				return sheet.WriteGeoJSON(ctx, answer, rows)
			default:
				made, err = s.packed(ctx, sheet, rows)
				return err
			}
		})
	// Sent once the read transaction is over.
	if err != nil || made == nil {
		return err
	}
	answer.w.Header().Set("Content-Length", strconv.FormatInt(made.Size, 10))
	_, err = io.Copy(answer, made)
	return err
}

// packed makes a Parquet once a place is free: it takes seconds, however slow who receives it.
func (s *server) packed(ctx context.Context, sheet *export.Sheet, rows export.Rows) (*export.File, error) {
	select {
	case s.packing <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-s.packing }()
	return s.parquet.Make(ctx, sheet, rows)
}

// sheet lays out the file and makes every check that can be made before it is written.
func (s *server) sheet(ctx context.Context, r *http.Request, who rules.Who, asked exportAsked,
	query *rules.ExportQuery,
) (*export.Sheet, error) {
	caller := s.askerOf(r, who.ID)
	sheet, problems := export.NewSheet(asked.format, query, asked.geometry,
		func(ctx context.Context, to *schema.Projection) error { return s.projector.Project(ctx, caller, to) })
	if problems != nil {
		return nil, &store.InvalidError{Problems: problems}
	}
	if err := sheet.Check(ctx); err != nil {
		return nil, err
	}
	if asked.format != export.Parquet {
		return sheet, nil
	}
	if s.parquet == nil {
		return nil, export.ErrUnavailable
	}
	return sheet, s.parquet.Check(ctx, sheet)
}

func exportRequest(r *http.Request) (exportAsked, rules.Who, error) {
	var asked exportAsked
	params, err := queryParams(r)
	if err != nil {
		return asked, rules.Who{}, err
	}
	var p problems
	format, present := p.single(params, export.ParamFormat)
	asked.format = export.Format(format)
	switch {
	case !present:
		p.Add(export.ParamFormat, schema.CodeRequired, nil)
	case !slices.Contains(export.Formats(), asked.format):
		p.Add(export.ParamFormat, schema.CodeValues, map[string]any{keyValues: export.Formats()})
	}
	if asked.format == export.GeoJSON {
		asked.geometry, _ = p.single(params, export.ParamGeometry)
		params.Del(export.ParamGeometry)
	}
	if asked.format == export.CSV {
		asked.csv.Raw = p.boolParam(params, export.ParamRaw)
		separator, given := p.single(params, export.ParamSeparator)
		if given && !slices.Contains(export.Separators(), separator) {
			p.Add(export.ParamSeparator, schema.CodeValues, map[string]any{keyValues: export.Separators()})
		}
		asked.csv.Semicolon = separator == export.Semicolon
		params.Del(export.ParamRaw)
		params.Del(export.ParamSeparator)
	}
	params.Del(export.ParamFormat)
	asked.params = params
	if err := p.err(); err != nil {
		return asked, rules.Who{}, err
	}
	who, err := readsAs(r, params[rules.ParamAs])
	return asked, who, err
}

// exportsOf reads the whole tables by the names of the route asked, within what its API allows.
func (s *server) exportsOf(r *http.Request, as []string) Exports {
	if lifted(r, as) {
		return s.exports
	}
	return s.versionAccess(apiOf(r), r.PathValue(pathVersion))
}

// describeExport sets the headers of an export of the table served under that name.
func describeExport(header http.Header, table string, format export.Format) {
	name := table + "-" + time.Now().UTC().Format(time.DateOnly) + "." + string(format)
	header.Set("Content-Type", format.ContentType())
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	header.Set("Cache-Control", "no-store")
}
