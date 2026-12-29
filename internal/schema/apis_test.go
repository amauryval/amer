package schema

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupAPITable(allows []string) []VersionTable {
	return []VersionTable{{Name: "items", Table: "items", Allows: allows,
		Fields: []VersionField{{Name: "title", Field: "title"}}}}
}

func Test_Generate_APICreate(t *testing.T) {
	tables := map[string]Existing{"items": {Table: setupSchemaTable("items", true, "title")}}
	all := Operations()
	shop := map[string][]Version{"shop": {{Name: "v1", VersionContent: VersionContent{On: true}}}}
	cases := []struct {
		name         string
		api          string
		apis         map[string][]Version
		taken        bool
		allows       []string
		wantProblems []string
		wantCreated  string
		wantTables   []VersionTable
	}{
		{name: "a named API made with its current version on", api: "shop", allows: all,
			wantCreated: "v1", wantTables: setupAPITable(all)},
		{name: "the operations kept in their order", api: "shop", allows: []string{"update", "read"},
			wantCreated: "v1", wantTables: setupAPITable([]string{"read", "update"})},
		{name: "a name with a capital", api: "Shop", allows: all, wantProblems: []string{"name pattern"}},
		{name: "an empty name", api: "", allows: all, wantProblems: []string{"name required"}},
		{name: "the reserved name api", api: "api", allows: all, wantProblems: []string{"name reserved"}},
		{name: "the reserved name ws", api: "ws", allows: all, wantProblems: []string{"name reserved"}},
		{name: "the reserved name main", api: "main", allows: all, wantProblems: []string{"name reserved"}},
		{name: "the reserved name v3", api: "v3", allows: all, wantProblems: []string{"name reserved"}},
		{name: "the reserved name v0", api: "v0", allows: all, wantProblems: []string{"name reserved"}},
		{name: "a name already taken", api: "shop", apis: shop, allows: all, wantProblems: []string{"name duplicate"}},
		{name: "a name the project takes", api: "shop", taken: true, allows: all, wantProblems: []string{"name taken"}},
		{name: "an allows missing", api: "shop", wantProblems: []string{"tables.0.allows required"}},
		{name: "an allows empty", api: "shop", allows: []string{}, wantProblems: []string{"tables.0.allows required"}},
		{name: "an allows of an unknown value", api: "shop", allows: []string{"fly"},
			wantProblems: []string{"tables.0.allows values"}},
		{name: "an allows repeated", api: "shop", allows: []string{"read", "read"},
			wantProblems: []string{"tables.0.allows duplicate"}},
	}
	now := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Tables: tables, APIs: c.apis, Now: now},
				Change{API: &VersionChange{API: c.api, Create: true, Taken: c.taken,
					Put: &VersionContent{Tables: setupAPITable(c.allows)}}})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, setupProblemKeys(problems))
				return
			}
			require.NotNil(t, effect)
			assert.Equal(t, c.wantCreated, effect.Created)
			assert.Equal(t, map[string]*VersionContent{"shop/" + c.wantCreated: {On: true, Tables: c.wantTables}},
				effect.Block.Versions())
		})
	}
}

func Test_Generate_APIPut(t *testing.T) {
	tables := map[string]Existing{"items": {Table: setupSchemaTable("items", true, "title")}}
	apis := map[string][]Version{"shop": {{Name: "v1", VersionContent: VersionContent{On: true,
		Tables: setupAPITable(Operations())}}}}
	cases := []struct {
		name         string
		on           bool
		allows       []string
		wantEmpty    bool
		wantProblems []string
		wantVersions map[string]*VersionContent
	}{
		{name: "the current one replaced, on whatever the put says", allows: []string{"read"},
			wantVersions: map[string]*VersionContent{"shop/v1": {On: true, Tables: setupAPITable([]string{"read"})}}},
		{name: "the same content", on: true, allows: Operations(), wantEmpty: true},
		{name: "an allows missing refused", on: true, wantProblems: []string{"tables.0.allows required"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Tables: tables, APIs: apis, Numbers: map[string]int{"shop": 1}},
				Change{API: &VersionChange{API: "shop", Put: &VersionContent{On: c.on, Tables: setupAPITable(c.allows)}}})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, setupProblemKeys(problems))
				return
			}
			require.NotNil(t, effect)
			assert.Equal(t, c.wantEmpty, effect.Empty())
			var got map[string]*VersionContent
			if effect.Block != nil {
				got = effect.Block.Versions()
			}
			assert.Equal(t, c.wantVersions, got)
		})
	}
}

func Test_Generate_APIFreeze(t *testing.T) {
	tables := map[string]Existing{"items": {Table: setupSchemaTable("items", true, "title")}}
	apis := map[string][]Version{"shop": {{Name: "v1", VersionContent: VersionContent{On: true,
		Tables: setupAPITable(Operations())}}}}
	cases := []struct {
		name         string
		api          string
		wantCreated  string
		wantVersions map[string]*VersionContent
	}{
		{name: "the main API frozen with the four operations", wantCreated: "v1",
			wantVersions: map[string]*VersionContent{"v1": {On: true, Tables: setupAPITable(Operations())}}},
		{name: "a named API frozen, the next number a copy of it", api: "shop", wantCreated: "v1",
			wantVersions: map[string]*VersionContent{"shop/v2": {On: true, Tables: setupAPITable(Operations())}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Tables: tables, APIs: apis, Numbers: map[string]int{"shop": 1}},
				Change{API: &VersionChange{API: c.api}})
			require.NoError(t, err)
			assert.Empty(t, problems)
			require.NotNil(t, effect)
			assert.Equal(t, c.wantCreated, effect.Created)
			assert.Equal(t, c.wantVersions, effect.Block.Versions())
		})
	}
}

func Test_Generate_APIRetire(t *testing.T) {
	now := time.Date(2026, 3, 4, 5, 6, 7, 890, time.FixedZone("zone", 3600))
	at := time.Date(2026, 3, 4, 4, 6, 7, 0, time.UTC)
	tables := setupAPITable(Operations())
	apis := map[string][]Version{"shop": {
		{Name: "v1", VersionContent: VersionContent{On: true, Tables: tables}},
		{Name: "v2", VersionContent: VersionContent{On: true, Tables: tables}},
		{Name: "v3", VersionContent: VersionContent{On: true, Tables: tables}},
	}}
	main := []Version{{Name: "v1", VersionContent: VersionContent{On: true}}}
	cases := []struct {
		name         string
		retirement   Retirement
		wantRetired  []string
		wantVersions map[string]*VersionContent
	}{
		{name: "the versions before the one kept deprecated", retirement: Retirement{Keep: "v2"},
			wantRetired:  []string{"v1"},
			wantVersions: map[string]*VersionContent{"shop/v1": {On: true, DeprecatedAt: &at, Tables: tables}}},
		{name: "the current one kept, the frozen ones deleted", retirement: Retirement{Keep: "v3", Delete: true},
			wantRetired:  []string{"v1", "v2"},
			wantVersions: map[string]*VersionContent{"shop/v1": nil, "shop/v2": nil}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Versions: main, APIs: apis, LastVersion: 1,
				Numbers: map[string]int{"shop": 3}, Now: now},
				Change{API: &VersionChange{API: "shop", Retire: &c.retirement}})
			require.NoError(t, err)
			assert.Empty(t, problems)
			require.NotNil(t, effect)
			assert.Equal(t, c.wantRetired, effect.Retired)
			assert.Equal(t, c.wantVersions, effect.Block.Versions())
		})
	}
}

func Test_Generate_APIDrop(t *testing.T) {
	tables := setupAPITable(Operations())
	apis := map[string][]Version{"shop": {
		{Name: "v1", VersionContent: VersionContent{On: true, Tables: tables}},
		{Name: "v2", VersionContent: VersionContent{On: true, Tables: tables}},
	}}
	effect, problems, err := Generate(Instance{APIs: apis, Numbers: map[string]int{"shop": 2}},
		Change{API: &VersionChange{API: "shop", Drop: true}})
	require.NoError(t, err)
	assert.Empty(t, problems)
	require.NotNil(t, effect)
	assert.Equal(t, map[string]*VersionContent{"shop/v1": nil, "shop/v2": nil}, effect.Block.Versions())
}
