package api

import (
	"context"
	"net/http"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Schema reads and changes the tables of the instance, for the administrator.
type Schema interface {
	Current() (*schema.Schema, int)
	Describe(ctx context.Context) (store.Description, error)
	Plan(ctx context.Context, change store.SchemaChange) (store.SchemaPlan, error)
	Change(ctx context.Context, change store.SchemaChange) (int, error)
	Preview(ctx context.Context, table string, public *schema.PublicDefinition) (store.Page, error)
}

// SchemaDescription is the schema of the instance.
type SchemaDescription struct {
	Version   int                               `json:"version"`
	Tables    map[string]store.TableDescription `json:"tables"`
	Functions map[string]FunctionDescription    `json:"functions"`
}

// FunctionDescription is who may call a function, and where it answers or that the binary lacks it.
type FunctionDescription struct {
	schema.FunctionAccess
	Method      string `json:"method,omitempty"`
	Path        string `json:"path,omitempty"`
	Missing     bool   `json:"missing,omitempty"`
	Description string `json:"description,omitempty"`
}

func (s *server) schemaRoutes() []Route {
	get, post, put := http.MethodGet, http.MethodPost, http.MethodPut
	table := "/api/schema/tables/{table}"
	return []Route{
		{Method: get, Pattern: "/api/schema", Access: AccessAdmin, handle: s.describeSchema},
		{Method: put, Pattern: table, Access: AccessAdmin, handle: s.putTable},
		{Method: http.MethodDelete, Pattern: table, Access: AccessAdmin, handle: s.dropTable},
		{Method: put, Pattern: "/api/schema/functions/{name}", Access: AccessAdmin, handle: s.putFunction},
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
//	@Failure	429	{object}	Problem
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
		Tables:    described.Tables,
		Functions: s.functionDescriptions(described.Functions),
	})
}

// functionDescriptions joins the functions of the binary with those the schema opens.
func (s *server) functionDescriptions(opened map[string]schema.FunctionAccess) map[string]FunctionDescription {
	all := map[string]FunctionDescription{}
	for name := range s.functions {
		all[name] = s.describedFunction(name, opened[name])
	}
	for name, access := range opened {
		all[name] = s.describedFunction(name, access)
	}
	return all
}

// describedFunction lists the roles even when there is none.
func (s *server) describedFunction(name string, access schema.FunctionAccess) FunctionDescription {
	access.Roles = append([]string{}, access.Roles...)
	function, ok := s.functions[name]
	if !ok {
		return FunctionDescription{FunctionAccess: access, Missing: true}
	}
	at := function.served(s.base, name)
	return FunctionDescription{FunctionAccess: access, Method: at.Method, Path: at.Path, Description: function.Description}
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
//	@Failure	429	{object}	Problem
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
