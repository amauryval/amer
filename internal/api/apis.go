package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const keyName = "name"

// APICreation is a named API to make from a schema version, and what its current version serves.
type APICreation struct {
	Version int                   `json:"version"`
	Name    string                `json:"name"`
	Tables  []schema.VersionTable `json:"tables"`
}

// APIReplacement is what the current version of a named API serves, from a schema version.
type APIReplacement struct {
	Version int                   `json:"version"`
	Tables  []schema.VersionTable `json:"tables"`
}

// APIRenaming is the new name of a named API, from a schema version.
type APIRenaming struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
}

// APICreated is the name of the API made, that of its current version and the new version of the
// schema.
type APICreated struct {
	Name    string `json:"name"`
	Current string `json:"current"`
	Version int    `json:"version"`
}

// listAPIs serves the APIs and their versions.
//
//	@Summary	The APIs, main first: their current version, its last use, what it serves and allows, and the frozen ones
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	store.APIList
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/apis [get]
func (s *server) listAPIs(w http.ResponseWriter, r *http.Request) {
	list, err := s.versions.ListAPIs(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, list)
}

// createAPI makes a named API, served under its name.
//
//	@Summary	Make a named API
//	@Tags		amer
//	@Param		body	body	APICreation	true	"Schema version, name and the tables served"
//	@Accept		json
//	@Produce	json
//	@Success	201	{object}	APICreated
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/apis [post]
func (s *server) createAPI(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := s.apiCreation(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	current, version, err := s.versions.CreateVersion(r.Context(), change)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusCreated, APICreated{Name: change.API.API, Current: current, Version: version})
}

// putAPI replaces what the current version of a named API serves.
//
//	@Summary	Replace what the current version of a named API serves
//	@Tags		amer
//	@Param		api		path	string			true	"API name"
//	@Param		body	body	APIReplacement	true	"Schema version and the tables served"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	ChangeAnswer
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
//	@Router		/apis/{api} [put]
func (s *server) putAPI(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := apiReplacement(apiPath(r), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, false, change)
}

// renameAPI gives a named API another name, its addresses those of it at once.
//
//	@Summary	Rename a named API
//	@Tags		amer
//	@Param		api		path	string		true	"API name"
//	@Param		body	body	APIRenaming	true	"Schema version and the new name"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	ChangeAnswer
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
//	@Router		/apis/{api}/name [put]
func (s *server) renameAPI(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := s.apiRenaming(apiPath(r), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, false, change)
}

func (s *server) apiRenaming(api string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyName)
	version := p.schemaVersion(body)
	name := p.requiredText(body, keyName)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	return versionChange(version,
		schema.VersionChange{API: api, Rename: &name, Taken: s.takenName(name)}), nil
}

// takenName reports a name the project's addresses hold; under a prefix none of them is Amer's.
func (s *server) takenName(name string) bool {
	return s.base == "" && s.taken[name] != ""
}

// dropAPI deletes a named API with all its versions.
//
//	@Summary	Delete a named API
//	@Tags		amer
//	@Param		api		path	string	true	"API name"
//	@Param		version	query	int		true	"Schema version the deletion is made from"
//	@Produce	json
//	@Success	200	{object}	ChangeAnswer
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/apis/{api} [delete]
func (s *server) dropAPI(w http.ResponseWriter, r *http.Request) {
	s.dropVersions(w, r, schema.VersionChange{API: apiPath(r), Drop: true})
}

func (s *server) apiCreation(body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyName, keyTables)
	version := p.schemaVersion(body)
	name := p.requiredText(body, keyName)
	p.required(body, keyTables)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	tables, err := servedTables(body)
	if err != nil {
		return store.SchemaChange{}, err
	}
	return versionChange(version, schema.VersionChange{API: name, Create: true, Taken: s.takenName(name),
		Put: &schema.VersionContent{Tables: tables}}), nil
}

func apiReplacement(api string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyTables)
	version := p.schemaVersion(body)
	p.required(body, keyTables)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	tables, err := servedTables(body)
	if err != nil {
		return store.SchemaChange{}, err
	}
	return versionChange(version,
		schema.VersionChange{API: api, Put: &schema.VersionContent{Tables: tables}}), nil
}
