package api

import (
	"context"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Schema reads and changes the tables of the instance, for the administrator.
type Schema interface {
	Current() (*schema.Schema, int)
	Describe(ctx context.Context) (store.Description, error)
	Plan(ctx context.Context, change store.SchemaChange) (store.SchemaPlan, error)
	Change(ctx context.Context, change store.SchemaChange) (int, error)
	MigrationFile(number int) (string, []byte, error)
	Preview(ctx context.Context, table string, public *schema.PublicDefinition) (store.Page, error)
}

// SchemaDescription is the schema of the instance and whether it can be changed here.
type SchemaDescription struct {
	Version   int                               `json:"version"`
	ReadOnly  string                            `json:"read_only"` // "", no_directory or not_writable
	Tables    map[string]store.TableDescription `json:"tables"`
	Functions map[string]FunctionDescription    `json:"functions"`
}

// FunctionDescription is whether a function is public, and whether the binary lacks it.
type FunctionDescription struct {
	Public  bool `json:"public"`
	Missing bool `json:"missing,omitempty"`
}

func (s *server) schemaRoutes() []Route {
	get, post, put := http.MethodGet, http.MethodPost, http.MethodPut
	table := "/api/schema/tables/{table}"
	return []Route{
		{Method: get, Pattern: "/api/schema", Access: AccessAdmin, handle: s.describeSchema},
		{Method: put, Pattern: table, Access: AccessAdmin, handle: s.putTable},
		{Method: http.MethodDelete, Pattern: table, Access: AccessAdmin, handle: s.dropTable},
		{Method: put, Pattern: "/api/schema/functions/{name}", Access: AccessAdmin, handle: s.putFunction},
		{Method: get, Pattern: "/api/schema/migrations/{number}", Access: AccessAdmin, handle: s.downloadMigration},
		{Method: post, Pattern: table + "/visitor", Access: AccessAdmin, handle: s.previewVisitor},
	}
}

// describeSchema serves the tables, their rules and the functions.
//
//	@Summary	The schema version, the tables and the functions
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	SchemaDescription
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/schema [get]
func (s *server) describeSchema(w http.ResponseWriter, r *http.Request) {
	described, err := s.schema.Describe(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, SchemaDescription{
		Version:   described.Version,
		ReadOnly:  described.ReadOnly,
		Tables:    described.Tables,
		Functions: s.functionDescriptions(described.Functions),
	})
}

// functionDescriptions joins the functions of the binary with those the schema opens.
func (s *server) functionDescriptions(public []string) map[string]FunctionDescription {
	all := map[string]FunctionDescription{}
	for name := range s.functions {
		all[name] = FunctionDescription{}
	}
	for _, name := range public {
		all[name] = FunctionDescription{Public: true, Missing: s.functions[name] == nil}
	}
	return all
}

// downloadMigration serves the file of a migration of the project.
//
//	@Summary	Download a migration of the project
//	@Tags		amer
//	@Param		number	path	int	true	"Migration number"
//	@Produce	application/sql
//	@Produce	json
//	@Success	200	{file}		file
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/schema/migrations/{number} [get]
func (s *server) downloadMigration(w http.ResponseWriter, r *http.Request) {
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	name, content, err := s.schema.MigrationFile(number)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "application/sql; charset=utf-8")
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	header.Set("Cache-Control", "no-store")
	if _, err := w.Write(content); err != nil {
		s.logFailure(r, slog.LevelDebug, "write the answer", err)
	}
}

// previewVisitor serves what a visitor would read under rules that are not saved.
//
//	@Summary	The first page a visitor would receive under the public rules given
//	@Tags		amer
//	@Param		table	path	string			true	"Table name"
//	@Param		body	body	PreviewRequest	true	"The rules to try"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	store.Page
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/schema/tables/{table}/visitor [post]
func (s *server) previewVisitor(w http.ResponseWriter, r *http.Request) {
	public, err := previewedRules(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page, err := s.schema.Preview(r.Context(), r.PathValue("table"), public)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, page)
}
