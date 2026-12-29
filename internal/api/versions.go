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
)

// Versions lists the versions of the API, freezes the current one and retires the former ones.
type Versions interface {
	ListVersions(ctx context.Context) (store.VersionList, error)
	CreateVersion(ctx context.Context, change store.SchemaChange) (string, int, error)
	RetireVersions(ctx context.Context, change store.SchemaChange) ([]string, int, error)
	// UsedVersion records that the version of that name answered a request.
	UsedVersion(name string)
}

// VersionCreation is the schema version the current version of the API is frozen from.
type VersionCreation struct {
	Version int `json:"version"`
}

// VersionReplacement is what a version becomes, and the schema version it was made from.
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

func (s *server) versionRoutes() []Route {
	all, one := "/api/versions", "/api/versions/{name}"
	return []Route{
		{Method: http.MethodGet, Pattern: all, Access: AccessAdmin, handle: s.listVersions},
		{Method: http.MethodPost, Pattern: all, Access: AccessAdmin, handle: s.createVersion},
		{Method: http.MethodPost, Pattern: all + "/retire", Access: AccessAdmin, handle: s.retireVersions,
			sharesAddress: true},
		{Method: http.MethodPut, Pattern: one, Access: AccessAdmin, handle: s.putVersion},
		{Method: http.MethodDelete, Pattern: one, Access: AccessAdmin, handle: s.dropVersion},
	}
}

// listVersions serves the versions of the API.
//
//	@Summary	The current version of the API and the frozen ones, by number, with their last use
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	store.VersionList
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/versions [get]
func (s *server) listVersions(w http.ResponseWriter, r *http.Request) {
	list, err := s.versions.ListVersions(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, list)
}

// createVersion goes to the next version of the API, the current one frozen, on.
//
//	@Summary		Freeze the current version of the API
//	@Description	It keeps the tables whose API is on, with all their fields; the next number becomes the current one.
//	@Tags			amer
//	@Param			body	body	VersionCreation	true	"Schema version"
//	@Accept			json
//	@Produce		json
//	@Success		201	{object}	VersionCreated
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		413	{object}	Problem
//	@Failure		429	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@x-access		"admin"
//	@Router			/versions [post]
func (s *server) createVersion(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := versionCreation(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	name, version, err := s.versions.CreateVersion(r.Context(), change)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	number, _ := schema.VersionNumber(name)
	s.writeJSON(w, r, http.StatusCreated,
		VersionCreated{Name: name, Current: schema.VersionName(number + 1), Version: version})
}

// putVersion replaces whether a version is on, whether it is deprecated and what it serves.
//
//	@Summary	Replace what a version of the API serves
//	@Tags		amer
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
//	@Router		/versions/{name} [put]
func (s *server) putVersion(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := versionReplacement(r.PathValue("name"), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, false, change)
}

// dropVersion deletes a version of the API, whose number is never given again.
//
//	@Summary	Delete a version of the API
//	@Tags		amer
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
//	@Router		/versions/{name} [delete]
func (s *server) dropVersion(w http.ResponseWriter, r *http.Request) {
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
	s.answerChange(w, r, false, versionChange(int(version),
		schema.VersionChange{Name: r.PathValue("name"), Drop: true}))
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

func versionCreation(body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion)
	version := p.schemaVersion(body)
	return versionChange(version, schema.VersionChange{}), p.err()
}

func versionReplacement(name string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyOn, keyDeprecated, keyTables)
	version := p.schemaVersion(body)
	for _, key := range []string{keyOn, keyDeprecated, keyTables} {
		if body[key] == nil {
			p.Add(key, schema.CodeRequired, nil)
		}
	}
	content := schema.VersionContent{On: p.flag(body, keyOn)}
	deprecated := p.flag(body, keyDeprecated)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	data, err := json.Marshal(body[keyTables])
	if err != nil {
		return store.SchemaChange{}, err
	}
	if content.Tables, err = schema.DecodeVersionTables(data); err != nil {
		return store.SchemaChange{}, bodyError(err)
	}
	return versionChange(version,
		schema.VersionChange{Name: name, Put: &content, Deprecated: deprecated}), nil
}
