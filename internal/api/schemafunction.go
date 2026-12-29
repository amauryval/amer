package api

import (
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	keyUsers = "users"
	keyRoles = "roles"
)

// FunctionRequest sets who may call a function, from a version of the schema.
type FunctionRequest struct {
	Version int `json:"version"`
	schema.FunctionAccess
}

// putFunction sets who may call a function.
//
//	@Summary		Set who may call a function
//	@Description	With dry_run=true nothing is written and the answer is the plan: changes, lost, problems.
//	@Tags			amer
//	@Param			name	path	string			true	"Function name"
//	@Param			dry_run	query	bool			false	"Only describe the change"
//	@Param			body	body	FunctionRequest	true	"Who may call it"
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
//	@Failure	429	{object}	Problem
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
	if !s.changesFunction(change.Function, change.Access) {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	s.answerChange(w, r, dryRun, change)
}

// changesFunction reports a function of the binary, or one it lacks being closed.
func (s *server) changesFunction(name string, access schema.FunctionAccess) bool {
	if _, ok := s.functions[name]; ok {
		return true
	}
	current, _ := s.schema.Current()
	return !access.Open() && current.Functions[name].Open()
}

func functionChange(name string, body map[string]any) (store.SchemaChange, error) {
	var p problems
	for _, key := range slices.Sorted(maps.Keys(body)) {
		if !slices.Contains([]string{keyVersion, keyPublic, keyUsers, keyRoles}, key) {
			p.Unknown(key)
		}
	}
	version := p.schemaVersion(body)
	if _, present := body[keyPublic]; !present {
		p.Add(keyPublic, schema.CodeRequired, nil)
	}
	access := schema.FunctionAccess{Public: p.flag(body, keyPublic), Users: p.flag(body, keyUsers),
		Roles: p.texts(body, keyRoles)}
	return store.SchemaChange{Version: version,
		Change: schema.Change{Function: name, Access: access}}, p.err()
}

// flag reads a boolean of the body, false when left out.
func (p *problems) flag(body map[string]any, key string) bool {
	given, present := body[key]
	value, isBool := given.(bool)
	if present && !isBool {
		p.wrongType(key, string(schema.Boolean))
	}
	return value
}

// texts reads an array of strings of the body, none when left out.
func (p *problems) texts(body map[string]any, key string) []string {
	given, present := body[key]
	list, isList := given.([]any)
	if present && !isList {
		p.wrongType(key, "array")
	}
	var texts []string
	for i, element := range list {
		text, isText := element.(string)
		if !isText {
			p.wrongType(fmt.Sprintf("%s.%d", key, i), string(schema.Text))
		}
		texts = append(texts, text)
	}
	return texts
}
