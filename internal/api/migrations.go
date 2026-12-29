package api

import (
	"context"
	"log/slog"
	"mime"
	"net/http"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const keyFrom = "from"

// Migrations tells and gathers the migrations of the project.
type Migrations interface {
	ListMigrations(ctx context.Context) (store.MigrationList, error)
	MigrationText(ctx context.Context, name string) (string, error)
	GatherMigrations(ctx context.Context, from string) (string, error)
}

// GatherRequest names the first migration to gather.
type GatherRequest struct {
	From string `json:"from"`
}

// GatherAnswer names the migration the others were gathered into.
type GatherAnswer struct {
	Name string `json:"name"`
}

func (s *server) migrationRoutes() []Route {
	get, path := http.MethodGet, "/api/migrations"
	return []Route{
		{Method: get, Pattern: path, Access: AccessAdmin, handle: s.listMigrations},
		{Method: get, Pattern: path + "/{name}", Access: AccessAdmin, handle: s.migrationText},
		{Method: http.MethodPost, Pattern: path + "/gather", Access: AccessAdmin, handle: s.gatherMigrations, sharesAddress: true},
	}
}

// listMigrations serves the migrations applied, latest first.
//
//	@Summary	The migrations of the project
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	store.MigrationList
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/migrations [get]
func (s *server) listMigrations(w http.ResponseWriter, r *http.Request) {
	list, err := s.migrations.ListMigrations(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, list)
}

// migrationText serves the text of one migration, as a file.
//
//	@Summary	The text of a migration
//	@Tags		amer
//	@Param		name	path	string	true	"Migration name"
//	@Produce	plain
//	@Success	200	{string}	string	"the SQL of the migration"
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/migrations/{name} [get]
func (s *server) migrationText(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	text, err := s.migrations.MigrationText(r.Context(), name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "text/plain; charset=utf-8")
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	header.Set("Cache-Control", "no-store")
	if _, err := w.Write([]byte(text)); err != nil {
		s.logFailure(r, slog.LevelDebug, "write the answer", err)
	}
}

// gatherMigrations gathers the migrations from one of them to the latest.
//
//	@Summary	Gather the last migrations into one
//	@Tags		amer
//	@Param		body	body	GatherRequest	true	"The first migration to gather"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	GatherAnswer
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/migrations/gather [post]
func (s *server) gatherMigrations(w http.ResponseWriter, r *http.Request) {
	from, err := gatheredFrom(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	name, err := s.migrations.GatherMigrations(r.Context(), from)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, GatherAnswer{Name: name})
}

func gatheredFrom(r *http.Request) (string, error) {
	body, err := writtenBody(r)
	if err != nil {
		return "", err
	}
	var p problems
	p.unknownKeys("", body, keyFrom)
	from := bodyValue[string](&p, body, keyFrom, wantedString)
	if _, present := body[keyFrom]; !present {
		p.Add(keyFrom, schema.CodeRequired, nil)
	}
	if err := p.err(); err != nil {
		return "", err
	}
	return *from, nil
}
