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
		admin      bool
		notServed  bool
		notPublic  bool
		wantFields []string
	}{
		{name: "the administrator reads every served field", table: "items", admin: true, wantFields: append(append(system, served...), "secret")},
		{name: "a visitor reads the id and the public fields", table: "items", wantFields: append([]string{schema.ColumnID}, served...)},
		{name: "the administrator reads a table that is not served", table: "items", admin: true, notServed: true, wantFields: append(append(system, served...), "secret")},
		{name: "a visitor reads no table that is not served", table: "items", notServed: true},
		{name: "a visitor reads no table that is not public", table: "items", notPublic: true},
		{name: "an unknown table", table: "nope", admin: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupRulesSchema()
			s.Tables["items"].API = !c.notServed
			if c.notPublic {
				s.Tables["items"].Public = nil
			}

			v, ok := Read(s, c.table, c.admin)

			require.Equal(t, c.wantFields != nil, ok)
			if ok {
				assert.Equal(t, c.wantFields, setupViewNames(v))
				assert.Equal(t, len(c.wantFields), v.Width())
			}
		})
	}
}
