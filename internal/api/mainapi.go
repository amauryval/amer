package api

import (
	"encoding/json"
	"net/http"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const keyAllows = "allows"

// MainAllows is what the main API allows from now on, by table, from a schema version; a table left
// out stays as it is.
type MainAllows struct {
	Version int                 `json:"version"`
	Allows  map[string][]string `json:"allows"`
}

// allowMain sets what the main API allows on the tables named.
//
//	@Summary		Set what the main API allows on tables
//	@Description	A table left out stays as it is. read, create, update and delete are allowed until said otherwise.
//	@Tags			amer
//	@Param			body	body	MainAllows	true	"Schema version and the operations by table"
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	ChangeAnswer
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
//	@Router			/apis/main [put]
func (s *server) allowMain(w http.ResponseWriter, r *http.Request) {
	body, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	change, err := mainAllows(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerChange(w, r, false, change)
}

func mainAllows(body map[string]any) (store.SchemaChange, error) {
	var p problems
	p.bodyKeys(body, keyVersion, keyAllows)
	version := p.schemaVersion(body)
	p.required(body, keyAllows)
	if err := p.err(); err != nil {
		return store.SchemaChange{}, err
	}
	data, err := json.Marshal(body[keyAllows])
	if err != nil {
		return store.SchemaChange{}, err
	}
	var allows map[string][]string
	if err := json.Unmarshal(data, &allows); err != nil {
		p.wrongType(keyAllows, "object")
		return store.SchemaChange{}, p.err()
	}
	return versionChange(version, schema.VersionChange{Allows: allows}), nil
}
