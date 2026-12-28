package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupViewNames(v *View) []string {
	names := make([]string, len(v.fields))
	for i, field := range v.fields {
		names[i] = field.Name
	}
	return names
}

func Test_Read(t *testing.T) {
	served := []string{"title", "n", "amount", "flag", "doc", "at", "day", "ref", "tags"}
	system := []string{schema.ColumnID, schema.ColumnCreatedAt, schema.ColumnUpdatedAt, schema.ColumnVersion}
	cases := []struct {
		name       string
		table      string
		who        Who
		notServed  bool
		notPublic  bool
		roles      map[string]schema.Right
		wantFields []string
	}{
		{name: "the administrator reads every served field", table: "items", who: Who{Administrator: true}, wantFields: append(append(system, served...), "secret", "pic")},
		{name: "a visitor reads the id and the public fields", table: "items", wantFields: append([]string{schema.ColumnID}, served...)},
		{name: "the administrator reads a table that is not served", table: "items", who: Who{Administrator: true}, notServed: true, wantFields: append(append(system, served...), "secret", "pic")},
		{name: "a visitor reads no table that is not served", table: "items", notServed: true},
		{name: "a visitor reads no table that is not public", table: "items", notPublic: true},
		{name: "an unknown table", table: "nope", who: Who{Administrator: true}},
		{name: "a read right reads every served field", table: "items", who: Who{Roles: []string{"editor"}},
			roles: map[string]schema.Right{"editor": schema.RightRead}, wantFields: append(append(system, served...), "secret", "pic")},
		{name: "a write right reads every served field", table: "items", who: Who{Roles: []string{"editor"}},
			roles: map[string]schema.Right{"editor": schema.RightWrite}, wantFields: append(append(system, served...), "secret", "pic")},
		{name: "a right reads no table that is not served", table: "items", who: Who{Roles: []string{"editor"}}, notServed: true,
			roles: map[string]schema.Right{"editor": schema.RightWrite}},
		{name: "a role without right reads the public view", table: "items", who: Who{Roles: []string{"viewer"}},
			roles: map[string]schema.Right{"editor": schema.RightWrite}, wantFields: append([]string{schema.ColumnID}, served...)},
		{name: "the widest right of the roles wins", table: "items", who: Who{Roles: []string{"reader", "editor"}},
			roles: map[string]schema.Right{"reader": schema.RightRead, "editor": schema.RightWrite}, wantFields: append(append(system, served...), "secret", "pic")},
		{name: "a role name is compared whatever the case", table: "items", who: Who{Roles: []string{"editor"}},
			roles: map[string]schema.Right{"Editor": schema.RightRead}, wantFields: append(append(system, served...), "secret", "pic")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupRulesSchema()
			s.Tables["items"].API = !c.notServed
			s.Tables["items"].Roles = c.roles
			if c.notPublic {
				s.Tables["items"].Public = nil
			}

			v, ok := Read(s, c.table, c.who)

			require.Equal(t, c.wantFields != nil, ok)
			if ok {
				assert.Equal(t, c.wantFields, setupViewNames(v))
				assert.Equal(t, len(c.wantFields), v.Width())
			}
		})
	}
}
