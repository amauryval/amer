package api

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	keyVersion = "version"
	keyPublic  = "public"
)

// TableRequest is a definition and the schema version it was made from.
type TableRequest struct {
	Version int `json:"version"`
	schema.Definition
}

// FunctionRequest opens or closes a function, from a version of the schema.
type FunctionRequest struct {
	Version int  `json:"version"`
	Public  bool `json:"public"`
}

// PreviewRequest is the public rules to try.
type PreviewRequest struct {
	Public schema.PublicDefinition `json:"public"`
}

// ChangeAnswer is the version of the schema after a change.
type ChangeAnswer struct {
	Version int `json:"version"`
}

// putTable creates a table, or brings it to the definition given.
//
//	@Summary		Create or change a table
//	@Description	A table renamed gives its former name in was, its new one being that of the path.
//	@Description	With dry_run=true nothing is written and the answer is the plan: changes, lost, problems.
//	@Tags			amer
//	@Param			table	path	string			true	"Table name"
//	@Param			dry_run	query	bool			false	"Only describe the change"
//	@Param			body	body	TableRequest	true	"The definition"
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	ChangeAnswer	"the new version; with dry_run, a store.SchemaPlan"
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		413	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@x-access		"admin"
//	@Router			/schema/tables/{table} [put]
func (s *server) putTable(w http.ResponseWriter, r *http.Request) {
	body, dryRun, err := changeBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := tableChange(r.PathValue("table"), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, dryRun, change)
}

// dropTable drops a table no other points at.
//
//	@Summary		Drop a table
//	@Description	With dry_run=true nothing is written and the answer is the plan: changes, lost, problems.
//	@Tags			amer
//	@Param			table	path	string	true	"Table name"
//	@Param			version	query	int		true	"Schema version the drop is made from"
//	@Param			dry_run	query	bool	false	"Only describe the change"
//	@Produce		json
//	@Success		200	{object}	ChangeAnswer	"the new version; with dry_run, a store.SchemaPlan"
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@x-access		"admin"
//	@Router			/schema/tables/{table} [delete]
func (s *server) dropTable(w http.ResponseWriter, r *http.Request) {
	var p problems
	params, err := p.query(r, keyVersion, paramDryRun)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	version := p.versionParam(params, keyVersion, 0)
	dryRun := p.dryRun(params)
	if err := p.err(); err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, dryRun, store.SchemaChange{Version: int(version),
		Change: schema.Change{Table: r.PathValue("table"), Drop: true}})
}

// putFunction opens a function to the public, or closes it.
//
//	@Summary		Open a function to the public, or close it
//	@Description	With dry_run=true nothing is written and the answer is the plan: changes, lost, problems.
//	@Tags			amer
//	@Param			name	path	string			true	"Function name"
//	@Param			dry_run	query	bool			false	"Only describe the change"
//	@Param			body	body	FunctionRequest	true	"Whether it is public"
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	ChangeAnswer	"the new version; with dry_run, a store.SchemaPlan"
//	@Failure		400	{object}	Problem
//	@Failure		401	{object}	Problem
//	@Failure		403	{object}	Problem
//	@Failure		404	{object}	Problem
//	@Failure		405	{object}	Problem
//	@Failure		409	{object}	Problem
//	@Failure		413	{object}	Problem
//	@Failure		500	{object}	Problem
//	@Failure		503	{object}	Problem
//	@x-access		"admin"
//	@Router			/schema/functions/{name} [put]
func (s *server) putFunction(w http.ResponseWriter, r *http.Request) {
	body, dryRun, err := changeBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := functionChange(r.PathValue("name"), body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.changesFunction(change.Function, change.Public) {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	s.answerChange(w, r, dryRun, change)
}

// changesFunction reports a function of the binary, or one it lacks being closed.
func (s *server) changesFunction(name string, public bool) bool {
	return s.functions[name] != nil || !public && slices.Contains(s.state.PublicFunctions(), name)
}

func (s *server) answerChange(w http.ResponseWriter, r *http.Request, dryRun bool, change store.SchemaChange) {
	var answer any
	var err error
	if dryRun {
		answer, err = s.schema.Plan(r.Context(), change)
	} else {
		var version int
		version, err = s.schema.Change(r.Context(), change)
		answer = ChangeAnswer{Version: version}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, answer)
}

// changeBody reads the body of a change and whether it is only to be described.
func changeBody(r *http.Request) (map[string]any, bool, error) {
	var p problems
	params, err := p.query(r, paramDryRun)
	if err != nil {
		return nil, false, err
	}
	dryRun := p.dryRun(params)
	if err := p.err(); err != nil {
		return nil, false, err
	}
	body, err := readObject(r.Body)
	return body, dryRun, err
}

func (p *problems) schemaVersion(body map[string]any) int {
	given, present := body[keyVersion]
	return int(p.version(keyVersion, given, present, 0))
}

// tableChange reads the version of a body, and the rest of it as a definition.
func tableChange(table string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	version := p.schemaVersion(body)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	delete(body, keyVersion)
	definition, err := definitionOf(body)
	return store.SchemaChange{Version: version,
		Change: schema.Change{Table: table, Put: definition}}, err
}

func functionChange(name string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	for _, key := range slices.Sorted(maps.Keys(body)) {
		if key != keyVersion && key != keyPublic {
			p.Unknown(key)
		}
	}
	version := p.schemaVersion(body)
	given, present := body[keyPublic]
	public, isBool := given.(bool)
	switch {
	case !present:
		p.Add(keyPublic, schema.CodeRequired, nil)
	case !isBool:
		p.wrongType(keyPublic, string(schema.Boolean))
	}
	return store.SchemaChange{Version: version,
		Change: schema.Change{Function: name, Public: public}}, p.err()
}

// definitionOf reads an object of the body; a key or a shape it cannot read is a wrong body.
func definitionOf(object map[string]any) (*schema.Definition, error) {
	data, err := json.Marshal(object)
	if err != nil {
		return nil, err
	}
	definition, err := schema.DecodeDefinition(data)
	if err != nil {
		return nil, bodyError(err)
	}
	return definition, nil
}

// previewedRules reads the body of a preview, the public rules alone.
func previewedRules(r *http.Request) (*schema.PublicDefinition, error) {
	body, err := writtenBody(r)
	if err != nil {
		return nil, err
	}
	for key := range body {
		if key != keyPublic {
			return nil, bodyError(errors.New("a preview takes public alone"))
		}
	}
	definition, err := definitionOf(body)
	if err != nil {
		return nil, err
	}
	if definition.Public == nil {
		var p problems
		p.Add(keyPublic, schema.CodeRequired, nil)
		return nil, p.err()
	}
	return definition.Public, nil
}
