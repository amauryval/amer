package api

import (
	"context"
	"net/http"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Projector converts the geometries of an answer to the projection asked, the callers taking turns.
type Projector interface {
	Project(ctx context.Context, caller string, to *schema.Projection) error
}

// project converts what a read holds in another projection than the one asked, once it is read.
func (s *server) project(r *http.Request, who rules.Who, answer any) error {
	var to *schema.Projection
	switch read := answer.(type) {
	case store.Page:
		to = read.Projection
	case store.Item:
		to = read.Projection
	}
	if to == nil || !to.Needed {
		return nil
	}
	return s.projector.Project(r.Context(), s.askerOf(r, who.ID), to)
}

// askerOf is who takes a turn at DuckDB: the user, or else the address of the visitor.
func (s *server) askerOf(r *http.Request, user string) string {
	if user != "" {
		return "user " + user
	}
	return "address " + s.limits.Visitor(r)
}
