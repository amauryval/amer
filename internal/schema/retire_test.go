package schema

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Retire(t *testing.T) {
	now := time.Date(2026, 3, 4, 5, 6, 7, 890, time.FixedZone("zone", 3600))
	at := time.Date(2026, 3, 4, 4, 6, 7, 0, time.UTC)
	earlier := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	frozen := []Version{
		{Name: "v1", VersionContent: VersionContent{On: true}},
		{Name: "v2", VersionContent: VersionContent{On: true}},
		{Name: "v3", VersionContent: VersionContent{On: true}},
	}
	withEarlier := []Version{
		{Name: "v1", VersionContent: VersionContent{On: true, DeprecatedAt: &earlier}},
		{Name: "v2", VersionContent: VersionContent{On: true}},
		{Name: "v3", VersionContent: VersionContent{On: true}},
	}
	cases := []struct {
		name         string
		versions     []Version
		retirement   Retirement
		wantEmpty    bool
		wantProblems []string
		wantRetired  []string
		wantVersions map[string]*VersionContent
	}{
		{name: "the versions before the one kept deprecated", versions: frozen, retirement: Retirement{Keep: "v3"},
			wantRetired: []string{"v1", "v2"}, wantVersions: map[string]*VersionContent{
				"v1": {On: true, DeprecatedAt: &at},
				"v2": {On: true, DeprecatedAt: &at},
			}},
		{name: "a deprecated version keeps its time and is still named", versions: withEarlier,
			retirement: Retirement{Keep: "v3"}, wantRetired: []string{"v1", "v2"},
			wantVersions: map[string]*VersionContent{"v2": {On: true, DeprecatedAt: &at}}},
		{name: "the current version kept", versions: frozen, retirement: Retirement{Keep: "v4"},
			wantRetired: []string{"v1", "v2", "v3"}, wantVersions: map[string]*VersionContent{
				"v1": {On: true, DeprecatedAt: &at},
				"v2": {On: true, DeprecatedAt: &at},
				"v3": {On: true, DeprecatedAt: &at},
			}},
		{name: "the first version kept, nothing before it", versions: frozen, retirement: Retirement{Keep: "v1"},
			wantEmpty: true, wantRetired: []string{}},
		{name: "an unknown version kept", versions: frozen, retirement: Retirement{Keep: "v9"},
			wantProblems: []string{"keep unknown"}},
		{name: "the versions before the one kept deleted", versions: frozen,
			retirement: Retirement{Keep: "v3", Delete: true}, wantRetired: []string{"v1", "v2"},
			wantVersions: map[string]*VersionContent{"v1": nil, "v2": nil}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Versions: c.versions, LastVersion: 3, Now: now},
				Change{API: &VersionChange{Retire: &c.retirement}})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, setupProblemKeys(problems))
				return
			}
			require.NotNil(t, effect)
			assert.Equal(t, c.wantEmpty, effect.Empty())
			assert.Equal(t, c.wantRetired, effect.Retired)
			var got map[string]*VersionContent
			if effect.Block != nil {
				got = effect.Block.Versions()
			}
			assert.Equal(t, c.wantVersions, got)
		})
	}
}

func Test_Generate_VersionDeprecated(t *testing.T) {
	tables := map[string]Existing{"items": {Table: setupSchemaTable("items", true, "title")}}
	served := []VersionTable{{Name: "items", Table: "items", Allows: Operations(), Fields: []VersionField{{Name: "title", Field: "title"}}}}
	now := time.Date(2026, 3, 4, 5, 6, 7, 890, time.FixedZone("zone", 3600))
	at := time.Date(2026, 3, 4, 4, 6, 7, 0, time.UTC)
	earlier := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	on := []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: served}}}
	deprecated := []Version{{Name: "v1", VersionContent: VersionContent{On: true, DeprecatedAt: &earlier, Tables: served}}}
	cases := []struct {
		name         string
		versions     []Version
		deprecated   bool
		wantEmpty    bool
		wantVersions map[string]*VersionContent
	}{
		{name: "deprecated now, to the second in UTC", versions: on, deprecated: true,
			wantVersions: map[string]*VersionContent{"v1": {On: true, DeprecatedAt: &at, Tables: served}}},
		{name: "deprecated again keeps its time", versions: deprecated, deprecated: true, wantEmpty: true},
		{name: "not deprecated clears its time", versions: deprecated,
			wantVersions: map[string]*VersionContent{"v1": {On: true, Tables: served}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Tables: tables, Versions: c.versions, LastVersion: 1, Now: now},
				Change{API: &VersionChange{Name: "v1", Put: &VersionContent{On: true, Tables: served},
					Deprecated: c.deprecated}})
			require.NoError(t, err)
			assert.Empty(t, problems)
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

func Test_Generate_RenamedKeepsDeprecation(t *testing.T) {
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	tables := map[string]Existing{"items": {Table: setupSchemaTable("items", true, "title")}}
	items := []VersionTable{{Name: "items", Table: "items", Fields: []VersionField{{Name: "title", Field: "title"}}}}
	versions := []Version{{Name: "v1", VersionContent: VersionContent{On: true, DeprecatedAt: &at, Tables: items}}}
	cases := []struct {
		name       string
		change     Change
		wantTables []VersionTable
	}{
		{name: "a table renamed", change: Change{Table: "things",
			Put: setupDefinition(t, `{"was":"items","fields":[{"name":"title","type":"text"}]}`)},
			wantTables: []VersionTable{{Name: "items", Table: "things", Fields: []VersionField{{Name: "title", Field: "title"}}}}},
		{name: "a field renamed", change: Change{Table: "items",
			Put: setupDefinition(t, `{"fields":[{"name":"titre","was":"title","type":"text"}]}`)},
			wantTables: []VersionTable{{Name: "items", Table: "items", Fields: []VersionField{{Name: "title", Field: "titre"}}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, _, err := Generate(Instance{Tables: tables, Versions: versions, LastVersion: 1}, c.change)
			require.NoError(t, err)
			assert.Equal(t, map[string]*VersionContent{"v1": {On: true, DeprecatedAt: &at, Tables: c.wantTables}},
				effect.Block.Versions())
		})
	}
}

func Test_DecodeBlock_VersionDeprecated(t *testing.T) {
	at := time.Date(2026, 3, 4, 3, 6, 7, 0, time.UTC)
	cases := []struct {
		name           string
		block          string
		wantDeprecated *time.Time
	}{
		{name: "no deprecated_at", block: `{"versions":{"v1":{"on":true,"tables":[]}}}`},
		{name: "deprecated_at null", block: `{"versions":{"v1":{"on":true,"deprecated_at":null,"tables":[]}}}`},
		{name: "deprecated_at a time", wantDeprecated: &at,
			block: `{"versions":{"v1":{"on":true,"deprecated_at":"2026-03-04T04:06:07+01:00","tables":[]}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block, err := DecodeBlock([]byte(c.block))
			require.NoError(t, err)
			version := block.Versions()["v1"]
			require.NotNil(t, version)
			assert.Equal(t, c.wantDeprecated, version.DeprecatedAt)
		})
	}
}
