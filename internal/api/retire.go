package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	keyKeep = "keep"
	keyHow  = "how"

	retireDeprecate = "deprecate"
	retireDelete    = "delete"
)

// VersionRetirement deprecates or deletes, as how says, every frozen version before the one kept.
type VersionRetirement struct {
	Version int    `json:"version"`
	Keep    string `json:"keep"`
	How     string `json:"how" enums:"deprecate,delete"`
}

// VersionsRetired is the new version of the schema and the names of the versions before the one kept.
type VersionsRetired struct {
	Version  int      `json:"version"`
	Versions []string `json:"versions"`
}

// retireVersions deprecates or deletes the former versions of an API, all or none.
//
//	@Summary		Retire the former versions of an API
//	@Description	Every frozen version before keep is deprecated or deleted, in one change of the schema.
//	@Tags			amer
//	@Param			api		path	string				true	"API name, main included"
//	@Param			body	body	VersionRetirement	true	"Schema version, the version kept and what is done"
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	VersionsRetired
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
//	@Router			/apis/{api}/versions/retire [post]
func (s *server) retireVersions(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := versionRetirement(apiPath(r), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	names, version, err := s.versions.RetireVersions(r.Context(), change)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, VersionsRetired{Version: version, Versions: names})
}

func versionRetirement(api string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyKeep, keyHow)
	version := p.schemaVersion(body)
	keep := p.requiredText(body, keyKeep)
	how := p.requiredText(body, keyHow)
	if how != "" && how != retireDeprecate && how != retireDelete {
		p.Add(keyHow, schema.CodeValues, map[string]any{"values": []string{retireDeprecate, retireDelete}})
	}
	return versionChange(version, schema.VersionChange{API: api,
		Retire: &schema.Retirement{Keep: keep, Delete: how == retireDelete}}), p.err()
}

// requiredText reads a string the body must hold.
func (p *problems) requiredText(body map[string]any, key string) string {
	if _, present := body[key]; !present {
		p.Add(key, schema.CodeRequired, nil)
	}
	if value := bodyValue[string](p, body, key, wantedString); value != nil {
		return *value
	}
	return ""
}
