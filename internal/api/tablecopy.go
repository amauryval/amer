package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/geofile"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/tablecopy"
)

const (
	keyFields   = "fields"
	keyLeaveOut = "leave_out"
	keyLayer    = "layer"
)

// TableCopies makes tables of data files.
type TableCopies interface {
	Check(ctx context.Context, src datafile.Source, req tablecopy.Request) (tablecopy.Report, error)
	Copy(ctx context.Context, src datafile.Source, req tablecopy.Request) (tablecopy.Started, error)
}

// LayerFiles lists the layers of the geographic files.
type LayerFiles interface {
	Layers(ctx context.Context, src datafile.Source) (geofile.File, error)
}

// TableCopyRequest is the table asked of a file; leave_out is read by the copy alone.
type TableCopyRequest struct {
	Version int               `json:"version"`
	Name    string            `json:"name"`
	Fields  []tablecopy.Field `json:"fields"`
	// Layer is that of a geographic file, required when it has several.
	Layer    string `json:"layer,omitempty"`
	LeaveOut bool   `json:"leave_out,omitempty"`
}

func (s *server) tableCopyRoutes() []Route {
	post := http.MethodPost
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/files/{id}/layers", Access: AccessAdmin, handle: s.fileLayers},
		{Method: post, Pattern: "/api/files/{id}/table/check", Access: AccessAdmin, handle: s.checkTableCopy},
		{Method: post, Pattern: "/api/files/{id}/table", Access: AccessAdmin, handle: s.copyTable},
	}
}

// fileLayers lists the layers of a geographic file.
//
//	@Summary		The layers of a geographic file
//	@Description	Of a GeoJSON, a GeoPackage, a KML or a zipped Shapefile, the format being told by the
//	@Description	content. Another file, a data file included, answers 422 unreadable_data.
//	@Tags			amer
//	@Param			id	path	string	true	"File id"
//	@Produce		json
//	@Success		200	{object}	geofile.File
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
//	@x-access		"admin"
//	@Router			/files/{id}/layers [get]
func (s *server) fileLayers(w http.ResponseWriter, r *http.Request) {
	src, err := s.dataSource(r, rules.Who{Administrator: true})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	found, err := s.layers.Layers(r.Context(), src)
	if err != nil {
		s.fail(w, r, s.contentGone(r, src, err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, found)
}

// checkTableCopy tells what the copy of a data file into a table would do.
//
//	@Summary		What the copy of a file into a new table would do
//	@Description	Nothing is written. Refused rows are counted once each, and by field and code with three examples at
//	@Description	most; shapes counts the values of each shape of each geometry column.
//	@Tags			amer
//	@Param			id		path	string				true	"File id"
//	@Param			body	body	TableCopyRequest	true	"The table, without leave_out"
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	tablecopy.Report
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		413	{object}	Problem
//	@Failure		422	{object}	Problem
//	@Failure		429	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@Failure		507	{object}	Problem
//	@x-access		"admin"
//	@Router			/files/{id}/table/check [post]
func (s *server) checkTableCopy(w http.ResponseWriter, r *http.Request) {
	src, req, err := s.tableCopyRequest(r, false)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	report, err := s.tableCopies.Check(r.Context(), src, req)
	if err != nil {
		s.fail(w, r, s.contentGone(r, src, err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, report)
}

// copyTable creates a table and starts the copy of a data file into it.
//
//	@Summary		Make a table of a data file or a geographic file
//	@Description	The table is created closed, then filled by the job _table. Rows that would be refused answer
//	@Description	422 refused_rows unless leave_out is true.
//	@Tags			amer
//	@Param			id		path	string				true	"File id"
//	@Param			body	body	TableCopyRequest	true	"The table"
//	@Accept			json
//	@Produce		json
//	@Success		202	{object}	tablecopy.Started
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		413	{object}	Problem
//	@Failure		422	{object}	Problem
//	@Failure		429	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@Failure		507	{object}	Problem
//	@x-access		"admin"
//	@Router			/files/{id}/table [post]
func (s *server) copyTable(w http.ResponseWriter, r *http.Request) {
	src, req, err := s.tableCopyRequest(r, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	started, err := s.tableCopies.Copy(r.Context(), src, req)
	if err != nil {
		s.fail(w, r, s.contentGone(r, src, err))
		return
	}
	s.writeJSON(w, r, http.StatusAccepted, started)
}

// tableCopyRequest reads the table asked and finds the file it is made of.
func (s *server) tableCopyRequest(r *http.Request, copies bool) (datafile.Source, tablecopy.Request, error) {
	body, err := writtenBody(r)
	if err != nil {
		return datafile.Source{}, tablecopy.Request{}, err
	}
	req, err := tableCopyOf(body, copies)
	if err != nil {
		return datafile.Source{}, req, err
	}
	src, err := s.dataSource(r, rules.Who{Administrator: true})
	if layer, ok := body[keyLayer].(string); ok {
		src.Layer = layer
	}
	return src, req, err
}

func tableCopyOf(body map[string]any, copies bool) (tablecopy.Request, error) {
	var p problems
	known := []string{keyVersion, keyName, keyFields, keyLayer}
	if copies {
		known = append(known, keyLeaveOut)
	}
	p.bodyKeys(body, known...)
	p.required(body, keyFields)
	req := tablecopy.Request{Version: p.schemaVersion(body), Name: p.requiredText(body, keyName),
		LeaveOut: p.flag(body, keyLeaveOut)}
	bodyValue[string](&p, body, keyLayer, wantedString)
	if err := p.err(); err != nil {
		return req, err
	}
	data, err := json.Marshal(body[keyFields])
	if err != nil {
		return req, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req.Fields); err != nil {
		return req, bodyError(err)
	}
	return req, nil
}
