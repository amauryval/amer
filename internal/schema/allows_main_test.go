package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Allows(t *testing.T) {
	tables := map[string]Existing{"items": {Table: setupSchemaTable("items", true, "title")}}
	cases := []struct {
		name         string
		allows       map[string][]string
		wantProblems []string
		wantEmpty    bool
	}{
		{name: "a table unknown", allows: map[string][]string{"ghost": {OpRead}},
			wantProblems: []string{"allows.ghost unknown"}},
		{name: "no operation", allows: map[string][]string{"items": {}},
			wantProblems: []string{"allows.items required"}},
		{name: "an unknown operation", allows: map[string][]string{"items": {"fly"}},
			wantProblems: []string{"allows.items values"}},
		{name: "an operation twice", allows: map[string][]string{"items": {OpRead, OpRead}},
			wantProblems: []string{"allows.items duplicate"}},
		{name: "all four as in place", allows: map[string][]string{"items": Operations()}, wantEmpty: true},
		{name: "an empty map", allows: map[string][]string{}, wantEmpty: true},
		{name: "a restriction", allows: map[string][]string{"items": {OpRead}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Tables: tables}, Change{API: &VersionChange{Allows: c.allows}})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, setupProblemKeys(problems))
				return
			}
			require.NotNil(t, effect)
			assert.Empty(t, problems)
			assert.Equal(t, c.wantEmpty, effect.Empty())
		})
	}
}

func Test_Generate_FreezeMainAllows(t *testing.T) {
	items := setupSchemaTable("items", true, "title")
	items.Allows = []string{OpRead}
	effect, problems, err := Generate(Instance{Tables: map[string]Existing{"items": {Table: items}}},
		Change{API: &VersionChange{}})
	require.NoError(t, err)
	assert.Empty(t, problems)
	require.NotNil(t, effect)
	assert.Equal(t, map[string]*VersionContent{"v1": {On: true, Tables: []VersionTable{
		{Name: "items", Table: "items", Allows: []string{OpRead}, Fields: []VersionField{{Name: "title", Field: "title"}}},
	}}}, effect.Block.Versions())
}
