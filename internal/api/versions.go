package api

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	keyOn         = "on"
	keyDeprecated = "deprecated"
	keyTables     = "tables"

	// The path segments of the administration of the APIs.
	pathAPI  = "api"
	pathName = "name"
)

// Versions lists the APIs, freezes their current versions and retires the former ones.
type Versions interface {
	ListAPIs(ctx context.Context) (store.APIList, error)
	// CreateVersion freezes a current version or makes an API, and returns the name of the version.
	CreateVersion(ctx context.Context, change store.SchemaChange) (string, int, error)
	RetireVersions(ctx context.Context, change store.SchemaChange) ([]string, int, error)
	// UsedVersion records that the version of that name of an API, "" the main one, answered.
	UsedVersion(api, name string)
}

// VersionCreation is the schema version a current version is frozen from.
type VersionCreation struct {
	Version int `json:"version"`
}

// VersionReplacement is what a frozen version becomes, and the schema version it was made from.
type VersionReplacement struct {
	Version    int                   `json:"version"`
	On         bool                  `json:"on"`
	Deprecated bool                  `json:"deprecated"`
	Tables     []schema.VersionTable `json:"tables"`
}

// VersionCreated is the name of the version frozen, that of the current one after it and the new
// version of the schema.
type VersionCreated struct {
	Name    string `json:"name"`
	Current string `json:"current"`
	Version int    `json:"version"`
}

// apiPath is the API an administration route names, "" for the main one.
func apiPath(r *http.Request) string {
	if name := r.PathValue(pathAPI); name != schema.MainAPI {
		return name
	}
	return ""
}

func (s *server) versionRoutes() []Route {
	all, api, frozen := "/api/apis", "/api/apis/{api}", "/api/apis/{api}/versions"
	one := frozen + "/{name}"
	return []Route{
		{Method: http.MethodGet, Pattern: all, Access: AccessAdmin, handle: s.listAPIs},
		{Method: http.MethodPost, Pattern: all, Access: AccessAdmin, handle: s.createAPI},
		{Method: http.MethodPut, Pattern: all + "/main", Access: AccessAdmin, handle: s.allowMain,
			sharesAddress: true},
		{Method: http.MethodPut, Pattern: api, Access: AccessAdmin, handle: s.putAPI},
		{Method: http.MethodPut, Pattern: api + "/name", Access: AccessAdmin, handle: s.renameAPI},
		{Method: http.MethodDelete, Pattern: api, Access: AccessAdmin, handle: s.dropAPI},
		{Method: http.MethodPost, Pattern: frozen, Access: AccessAdmin, handle: s.createVersion},
		{Method: http.MethodPost, Pattern: frozen + "/retire", Access: AccessAdmin, handle: s.retireVersions,
			sharesAddress: true},
		{Method: http.MethodPut, Pattern: one, Access: AccessAdmin, handle: s.putVersion},
		{Method: http.MethodDelete, Pattern: one, Access: AccessAdmin, handle: s.dropVersion},
	}
}

// createVersion goes to the next version of an API, the current one frozen, on.
//
//	@Summary		Freeze the current version of an API
//	@Description	That of main keeps the tables whose API is on, with all their fields; that of a named one is copied.
//	@Tags			amer
//	@Param			api		path	string			true	"API name, main included"
//	@Param			body	body	VersionCreation	true	"Schema version"
//	@Accept			json
//	@Produce		json
//	@Success		201	{object}	VersionCreated
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		413	{object}	Problem
//	@Failure		429	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@x-access		"admin"
//	@Router			/apis/{api}/versions [post]
func (s *server) createVersion(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := versionCreation(apiPath(r), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	name, version, err := s.versions.CreateVersion(r.Context(), change)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusCreated,
		VersionCreated{Name: name, Current: s.following(apiPath(r), name), Version: version})
}

// following is the name of the current version once that of the name given is frozen: the next
// number, or further for a named API which took the name of an earlier one.
func (s *server) following(api, frozen string) string {
	current, _ := s.schema.Current()
	if served, named := current.ServedVersion(api, ""); named {
		return served.Name
	}
	number, _ := schema.VersionNumber(frozen)
	return schema.VersionName(number + 1)
}

// putVersion replaces whether a frozen version is on, whether it is deprecated and what it serves.
//
//	@Summary	Replace what a frozen version of an API serves
//	@Tags		amer
//	@Param		api		path	string				true	"API name, main included"
//	@Param		name	path	string				true	"Version name"
//	@Param		body	body	VersionReplacement	true	"Schema version, on, deprecated and the tables served"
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
//	@Router		/apis/{api}/versions/{name} [put]
func (s *server) putVersion(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := versionReplacement(apiPath(r), r.PathValue(pathName), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, false, change)
}

// dropVersion deletes a frozen version of an API, whose number is never given again.
//
//	@Summary	Delete a frozen version of an API
//	@Tags		amer
//	@Param		api		path	string	true	"API name, main included"
//	@Param		name	path	string	true	"Version name"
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
//	@Router		/apis/{api}/versions/{name} [delete]
func (s *server) dropVersion(w http.ResponseWriter, r *http.Request) {
	s.dropVersions(w, r, schema.VersionChange{API: apiPath(r), Name: r.PathValue(pathName), Drop: true})
}

// dropVersions makes a deletion from the schema version its parameter gives.
func (s *server) dropVersions(w http.ResponseWriter, r *http.Request, change schema.VersionChange) {
	var p problems
	params, err := p.query(r, keyVersion)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	version := p.versionParam(params, keyVersion, 0)
	if err := p.err(); err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, false, versionChange(int(version), change))
}

func versionChange(from int, change schema.VersionChange) store.SchemaChange {
	return store.SchemaChange{Version: from, Change: schema.Change{API: &change}}
}

// bodyKeys refuses the keys of a body that are not the known ones.
func (p *problems) bodyKeys(body map[string]any, known ...string) {
	for _, key := range slices.Sorted(maps.Keys(body)) {
		if !slices.Contains(known, key) {
			p.Unknown(key)
		}
	}
}

func versionCreation(api string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion)
	version := p.schemaVersion(body)
	return versionChange(version, schema.VersionChange{API: api}), p.err()
}

func versionReplacement(api, name string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyOn, keyDeprecated, keyTables)
	version := p.schemaVersion(body)
	p.required(body, keyOn, keyDeprecated, keyTables)
	content := schema.VersionContent{On: p.flag(body, keyOn)}
	deprecated := p.flag(body, keyDeprecated)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	var err error
	if content.Tables, err = servedTables(body); err != nil {
		return store.SchemaChange{}, err
	}
	return versionChange(version,
		schema.VersionChange{API: api, Name: name, Put: &content, Deprecated: deprecated}), nil
}

func (p *problems) required(body map[string]any, keys ...string) {
	for _, key := range keys {
		if body[key] == nil {
			p.Add(key, schema.CodeRequired, nil)
		}
	}
}

// servedTables reads the tables of a content sent.
func servedTables(body map[string]any) ([]schema.VersionTable, error) {
	data, err := json.Marshal(body[keyTables])
	if err != nil {
		return nil, err
	}
	tables, err := schema.DecodeVersionTables(data)
	if err != nil {
		return nil, bodyError(err)
	}
	return tables, nil
}
