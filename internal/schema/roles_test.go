package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Table_RightOf(t *testing.T) {
	cases := []struct {
		name  string
		roles map[string]Right
		held  []string
		want  Right
	}{
		{name: "no role held", roles: map[string]Right{"editor": RightWrite}, held: []string{"viewer"}},
		{name: "a table without roles", held: []string{"editor"}},
		{name: "a read right", roles: map[string]Right{"editor": RightRead}, held: []string{"editor"}, want: RightRead},
		{name: "a write right", roles: map[string]Right{"editor": RightWrite}, held: []string{"editor"}, want: RightWrite},
		{name: "the widest right wins", roles: map[string]Right{"reader": RightRead, "editor": RightWrite},
			held: []string{"reader", "editor"}, want: RightWrite},
		{name: "names compared whatever the case", roles: map[string]Right{"Editor": RightRead}, held: []string{"editor"}, want: RightRead},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			table := &Table{Roles: c.roles}

			assert.Equal(t, c.want, table.RightOf(c.held))
		})
	}
}

func Test_Schema_RoleNames(t *testing.T) {
	cases := []struct {
		name      string
		tables    map[string]map[string]Right
		functions map[string]FunctionAccess
		besides   []string
		want      []string
	}{
		{name: "no table names a role", tables: map[string]map[string]Right{"items": nil}},
		{name: "roles of every table, sorted", tables: map[string]map[string]Right{
			"items":   {"viewer": RightRead, "editor": RightWrite},
			"parents": {"editor": RightRead},
		}, want: []string{"editor", "viewer"}},
		{name: "roles of the functions too, sorted with the tables'", tables: map[string]map[string]Right{
			"items": {"viewer": RightRead},
		}, functions: map[string]FunctionAccess{"f": {Roles: []string{"editor"}}}, want: []string{"editor", "viewer"}},
		{name: "roles given besides join those of the tables, each once whatever the case", tables: map[string]map[string]Right{
			"items": {"viewer": RightRead, "editor": RightWrite},
		}, besides: []string{"b", "A"}, want: []string{"A", "b", "editor", "viewer"}},
		{name: "a role given besides twice in two cases is named once", tables: map[string]map[string]Right{"items": nil},
			besides: []string{"b", "B"}, want: []string{"b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupRolesSchema(c.tables)
			s.Functions = c.functions

			assert.Equal(t, c.want, s.RoleNames(c.besides...))
		})
	}
}

func Test_Schema_RoleNames_case(t *testing.T) {
	s := setupRolesSchema(map[string]map[string]Right{
		"items":   {"Editor": RightRead},
		"parents": {"editor": RightWrite},
	})
	s.Functions = map[string]FunctionAccess{"f": {Roles: []string{"EDITOR"}}}

	assert.Len(t, s.RoleNames(), 1)
}

func Test_Schema_TablesNaming(t *testing.T) {
	s := setupRolesSchema(map[string]map[string]Right{
		"items":   {"editor": RightWrite},
		"parents": {"viewer": RightRead},
		"notes":   {"Editor": RightRead},
	})

	assert.ElementsMatch(t, []string{"items", "notes"}, s.TablesNaming("editor"))
	assert.Empty(t, s.TablesNaming("nobody"))
}

func setupRolesSchema(tables map[string]map[string]Right) *Schema {
	s := &Schema{Tables: map[string]*Table{}}
	for name, roles := range tables {
		s.Tables[name] = &Table{Roles: roles}
	}
	return s
}

func Test_Existing_Definition_roles(t *testing.T) {
	cases := []struct {
		name         string
		roles        map[string]Right
		realtime     bool
		wantRoles    map[string]Right
		wantRealtime bool
	}{
		{name: "unset", wantRoles: map[string]Right{}},
		{name: "set", roles: map[string]Right{"editor": RightWrite}, realtime: true,
			wantRoles: map[string]Right{"editor": RightWrite}, wantRealtime: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			definition := Existing{Table: &Table{Roles: c.roles, Realtime: c.realtime}}.Definition()

			require.NotNil(t, definition.Roles)
			assert.Equal(t, c.wantRoles, definition.Roles)
			assert.Equal(t, c.wantRealtime, definition.Realtime)
		})
	}
}
