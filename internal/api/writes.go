package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/store"
)

// Writes applies the writes of someone signed in, all or none, within their rights.
type Writes interface {
	Apply(ctx context.Context, by rules.Who, writes []store.Write) ([]store.Record, error)
}

type batchAnswer struct {
	Items []store.Record `json:"items"`
}

// writer is who a write is made by, and the as of its query.
type writer struct {
	by rules.Who
	as []string
}

// writeQuery reads the query of a write: as, read as on a read, and the parameters named.
func writeQuery(r *http.Request, p *problems, named ...string) (writer, url.Values, error) {
	params, err := p.query(r, append(named, rules.ParamAs)...)
	if err != nil {
		return writer{}, nil, err
	}
	as := p.asParam(params)
	by, err := readsAs(r, as)
	return writer{by: by, as: as}, params, err
}

// writtenRecords reads the body of a write of records, a JSON object alone, and its query.
func writtenRecords(r *http.Request) (writer, map[string]any, error) {
	var p problems
	from, _, err := writeQuery(r, &p)
	if err == nil {
		err = p.err()
	}
	if err != nil {
		return from, nil, err
	}
	body, err := readObject(r.Body)
	return from, body, err
}

// The routes of the tables are described by the OpenAPI the instance makes (ADR-0022), not by swag.
func (s *server) createRecord(w http.ResponseWriter, r *http.Request, _ rules.Who) {
	from, values, err := writtenRecords(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeOne(w, r, from, http.StatusCreated,
		store.Write{Op: store.Create, Table: r.PathValue("table"), Values: values})
}

func (s *server) updateRecord(w http.ResponseWriter, r *http.Request, _ rules.Who) {
	from, values, err := writtenRecords(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var p problems
	given, present := values[paramVersion]
	version := p.wholeNumber(paramVersion, given, present, 1)
	if err := p.err(); err != nil {
		s.fail(w, r, err)
		return
	}
	delete(values, paramVersion)
	s.writeOne(w, r, from, http.StatusOK, store.Write{Op: store.Update, Table: r.PathValue("table"),
		ID: r.PathValue("id"), Version: version, Values: values})
}

func (s *server) deleteRecord(w http.ResponseWriter, r *http.Request, _ rules.Who) {
	var p problems
	from, params, err := writeQuery(r, &p, paramVersion)
	var version int64
	if err == nil {
		version = p.versionParam(params, paramVersion, 1)
		err = p.err()
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeOne(w, r, from, http.StatusNoContent, store.Write{Op: store.Delete, Table: r.PathValue("table"),
		ID: r.PathValue("id"), Version: version})
}

func (s *server) writeOne(w http.ResponseWriter, r *http.Request, from writer, status int,
	write store.Write,
) {
	records, err := s.writesOf(r, from.as).Apply(r.Context(), from.by, []store.Write{write})
	var failed *store.WriteError
	switch {
	case errors.As(err, &failed):
		s.fail(w, r, failed.Err)
	case err != nil:
		s.fail(w, r, err)
	case status == http.StatusNoContent:
		w.WriteHeader(status)
	default:
		s.writeJSON(w, r, status, store.Item{Item: records[0]})
	}
}

func (s *server) batch(w http.ResponseWriter, r *http.Request, _ rules.Who) {
	from, body, err := writtenRecords(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writes, err := batchWrites(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	records, err := s.writesOf(r, from.as).Apply(r.Context(), from.by, writes)
	if err != nil {
		s.fail(w, r, inBatch(err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, batchAnswer{Items: records})
}
