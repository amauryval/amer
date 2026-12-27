package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/amauryval/amer/internal/store"
)

// Writes applies the writes of the administrator, all or none.
type Writes interface {
	Apply(ctx context.Context, writes []store.Write) ([]store.Record, error)
}

type batchAnswer struct {
	Items []store.Record `json:"items"`
}

// The routes of the tables are described by the OpenAPI the instance makes (ADR-0022), not by swag.
func (s *server) createRecord(w http.ResponseWriter, r *http.Request) {
	values, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeOne(w, r, http.StatusCreated,
		store.Write{Op: store.Create, Table: r.PathValue("table"), Values: values})
}

func (s *server) updateRecord(w http.ResponseWriter, r *http.Request) {
	values, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var p problems
	given, present := values[paramVersion]
	version := p.version(paramVersion, given, present, 1)
	if err := p.err(); err != nil {
		s.fail(w, r, err)
		return
	}
	delete(values, paramVersion)
	s.writeOne(w, r, http.StatusOK, store.Write{Op: store.Update, Table: r.PathValue("table"),
		ID: r.PathValue("id"), Version: version, Values: values})
}

func (s *server) deleteRecord(w http.ResponseWriter, r *http.Request) {
	version, err := queryVersion(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeOne(w, r, http.StatusNoContent, store.Write{Op: store.Delete, Table: r.PathValue("table"),
		ID: r.PathValue("id"), Version: version})
}

func (s *server) writeOne(w http.ResponseWriter, r *http.Request, status int, write store.Write) {
	records, err := s.writes.Apply(r.Context(), []store.Write{write})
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

func (s *server) batch(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writes, err := batchWrites(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	records, err := s.writes.Apply(r.Context(), writes)
	if err != nil {
		s.fail(w, r, inBatch(err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, batchAnswer{Items: records})
}
