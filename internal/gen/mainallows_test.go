package gen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
)

func setupMainAllows() *schema.Schema {
	roles := map[string]schema.Right{"reader": schema.RightRead, "editor": schema.RightWrite}
	return &schema.Schema{Tables: map[string]*schema.Table{
		"a": {Name: "a", API: true, Allows: []string{schema.OpRead}, Roles: roles,
			Fields: []*schema.Field{{Name: "title", Type: schema.Text}}},
		"b": {Name: "b", API: true, Allows: []string{schema.OpCreate}, Roles: roles,
			Fields: []*schema.Field{{Name: "title", Type: schema.Text}}},
		"c": {Name: "c", API: true, Roles: roles,
			Fields: []*schema.Field{
				{Name: "title", Type: schema.Text},
				{Name: "owner", Type: schema.Relation, Target: "a"},
				{Name: "other", Type: schema.Relation, Target: "b"},
			}},
	}}
}

func Test_MainOpenAPI_allows(t *testing.T) {
	document := setupDocument(t, setupMainAllows(), nil)

	assert.Equal(t, []string{
		"delete /api/table/c/{id}", "get /api/table/a", "get /api/table/a/export", "get /api/table/a/{id}", "get /api/table/c",
		"get /api/table/c/export",
		"get /api/table/c/{id}", "patch /api/table/c/{id}", "post /api/batch", "post /api/table/b",
		"post /api/table/c",
	}, operationsOf(t, document))
}

func Test_MainOpenAPI_noBatch(t *testing.T) {
	s := &schema.Schema{Tables: map[string]*schema.Table{
		"a": {Name: "a", API: true, Allows: []string{schema.OpRead},
			Fields: []*schema.Field{{Name: "title", Type: schema.Text}}},
		"z": {Name: "z", Fields: []*schema.Field{{Name: "title", Type: schema.Text}}},
	}}

	document := setupDocument(t, s, nil)

	assert.Equal(t, []string{"get /api/table/a", "get /api/table/a/export", "get /api/table/a/{id}"}, operationsOf(t, document))
}

func Test_MainTypeScript_allows(t *testing.T) {
	written := gen.TypeScript(setupMainAllows(), gen.Added{})

	assert.Equal(t, "export type CreateTables = 'b' | 'c'", section(written, "export type CreateTables "))
	assert.Equal(t, "export type UpdateTables = 'c'", section(written, "export type UpdateTables "))
	assert.Equal(t, "export type DeleteTables = 'c'", section(written, "export type DeleteTables "))
	assertSection(t, written, "export interface UserTables ", []string{"    a: {", "    b: {", "    c: {"}, nil)
	assertSection(t, written, "export interface UserFilters ", []string{"    a: {", "    c: {"}, []string{"    b: {"})
	assertSection(t, written, "export interface UserRelations ", []string{"    c: {", "        owner: 'a'"},
		[]string{"other"})
}
