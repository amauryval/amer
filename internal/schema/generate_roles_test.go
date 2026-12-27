package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_roles(t *testing.T) {
	cases := []struct {
		name         string
		put          string
		wantRoles    map[string]Right
		wantRealtime bool
	}{
		{name: "roles and realtime of a table kept", put: titleFields + `,"roles":{"editor":"write"},"realtime":true}`,
			wantRoles: map[string]Right{"editor": RightWrite}, wantRealtime: true},
		{name: "a table without roles has none", put: titleFields + `}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())

			m, problems, err := Generate(in, Change{Table: "items", Put: setupDefinition(t, c.put)})

			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			s := setupRenamed(t, m, "items")
			assert.Equal(t, c.wantRoles, s.Tables["items"].Roles)
			assert.Equal(t, c.wantRealtime, s.Tables["items"].Realtime)
		})
	}
}

func Test_Generate_roles_rename(t *testing.T) {
	in := setupInstance(t, setupItemsColumns())

	m, problems, err := Generate(in, Change{Table: "notes", Put: setupDefinition(t,
		titleFields+`,"was":"items","roles":{"editor":"write"},"realtime":true}`)})

	require.NoError(t, err)
	require.Empty(t, problems)
	require.NotNil(t, m)
	require.NotNil(t, m.Rename)
	s := setupRenamed(t, m, "items")
	assert.Equal(t, map[string]Right{"editor": RightWrite}, s.Tables["items"].Roles)
	assert.True(t, s.Tables["items"].Realtime)
}

func setupRenamed(t *testing.T, m *Effect, table string) *Schema {
	t.Helper()
	rules := NewRules()
	rules.Apply(m.Block)
	columns := map[string][]Column{table: setupItemsColumns()["items"]}
	s, err := Resolve(rules, columns)
	require.NoError(t, err)
	return s
}
