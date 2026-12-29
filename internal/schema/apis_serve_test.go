package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseRef(t *testing.T) {
	cases := []struct {
		name        string
		ref         string
		wantOK      bool
		wantAPI     string
		wantVersion string
	}{
		{name: "the main API as the current version", ref: "", wantOK: true},
		{name: "a version of the main API", ref: "v1", wantOK: true, wantVersion: "v1"},
		{name: "a named API as its current version", ref: "shop", wantOK: true, wantAPI: "shop"},
		{name: "a version of a named API", ref: "shop/v1", wantOK: true, wantAPI: "shop", wantVersion: "v1"},
		{name: "main as the main API", ref: "main", wantOK: true},
		{name: "a version of main as the main API", ref: "main/v1", wantOK: true, wantVersion: "v1"},
		{name: "a named API with a name that is no version", ref: "shop/x"},
		{name: "a named API with a capital", ref: "Shop"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			api, version, ok := ParseRef(c.ref)
			assert.Equal(t, c.wantOK, ok)
			if !c.wantOK {
				return
			}
			assert.Equal(t, c.wantAPI, api)
			assert.Equal(t, c.wantVersion, version)
		})
	}
}

func Test_Schema_NamedAPI(t *testing.T) {
	s := &Schema{
		Tables: map[string]*Table{"items": setupSchemaTable("items", true, "title")},
		APIs: map[string][]Version{"shop": {
			{Name: "v1", VersionContent: VersionContent{On: true, Tables: setupAPITable(Operations())}},
			{Name: "v2", VersionContent: VersionContent{Tables: setupAPITable(Operations())}},
		}},
	}
	cases := []struct {
		name         string
		api          string
		version      string
		wantName     string
		wantStanding Standing
		wantServed   bool
	}{
		{name: "the current one of a named API", api: "shop", wantName: "v2", wantStanding: FrozenVersion},
		{name: "a frozen one of a named API on", api: "shop", version: "v1", wantName: "v1",
			wantStanding: FrozenVersion, wantServed: true},
		{name: "a number the named API never froze", api: "shop", version: "v3", wantStanding: NoVersion},
		{name: "an unknown named API", api: "nope", wantStanding: NoVersion},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			version, standing := s.Named(c.api, c.version)
			assert.Equal(t, c.wantName, version.Name)
			assert.Equal(t, c.wantStanding, standing)
			_, served := s.ServedVersion(c.api, c.version)
			assert.Equal(t, c.wantServed, served)
		})
	}
}

func Test_Schema_ContractAPI(t *testing.T) {
	s := &Schema{
		Tables: map[string]*Table{"items": setupSchemaTable("items", true, "title")},
		APIs: map[string][]Version{"shop": {
			{Name: "v1", VersionContent: VersionContent{On: true, Tables: setupAPITable(Operations())}},
		}},
	}
	cases := []struct {
		name    string
		version string
		wantOK  bool
	}{
		{name: "the current one of a named API", wantOK: true},
		{name: "a frozen one of a named API", version: "v1", wantOK: true},
		{name: "an unknown version of a named API", version: "v9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := s.Contract("shop", c.version)
			assert.Equal(t, c.wantOK, ok)
			if !c.wantOK {
				assert.Nil(t, got)
				return
			}
			assert.Contains(t, got.Tables, "items")
		})
	}
}

func Test_CheckServed_API(t *testing.T) {
	shop := map[string][]Version{"shop": {
		{Name: "v1", VersionContent: VersionContent{On: true, Tables: setupAPITable(Operations())}},
	}}
	renamed := map[string][]Version{"shop": {
		{Name: "v1", VersionContent: VersionContent{On: true, Tables: []VersionTable{
			{Name: "items", Table: "things", Allows: Operations(), Fields: []VersionField{{Name: "title", Field: "title"}}},
		}}},
	}}
	items := map[string]*Table{"items": setupSchemaTable("items", true, "title")}
	retyped := setupSchemaTable("items", true, "title")
	retyped.Field("title").Type = "integer"
	cases := []struct {
		name   string
		after  *Schema
		rename *TableRename
		want   *ServedError
	}{
		{name: "nothing changed", after: &Schema{Tables: items, APIs: shop}},
		{name: "a served table dropped", after: &Schema{Tables: map[string]*Table{}, APIs: shop},
			want: &ServedError{Table: "items", Versions: []string{"shop/v1"}}},
		{name: "a served field dropped", after: &Schema{Tables: map[string]*Table{
			"items": setupSchemaTable("items", true)}, APIs: shop},
			want: &ServedError{Table: "items", Field: "title", Versions: []string{"shop/v1"}}},
		{name: "a served field retyped", after: &Schema{Tables: map[string]*Table{"items": retyped}, APIs: shop},
			want: &ServedError{Table: "items", Field: "title", Versions: []string{"shop/v1"}}},
		{name: "a field added is not served", after: &Schema{Tables: map[string]*Table{
			"items": setupSchemaTable("items", true, "title", "extra")}, APIs: shop}},
		{name: "a served table renamed and followed", rename: &TableRename{From: "items", To: "things"},
			after: &Schema{Tables: map[string]*Table{"things": setupSchemaTable("things", true, "title")},
				APIs: renamed}},
		{name: "a served table renamed and not followed", rename: &TableRename{From: "items", To: "things"},
			after: &Schema{Tables: map[string]*Table{"things": setupSchemaTable("things", true, "title")},
				APIs: shop},
			want: &ServedError{Table: "items", Versions: []string{"shop/v1"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := &Schema{Tables: items, APIs: shop}
			err := CheckServed(before, c.after, c.rename)
			if c.want == nil {
				assert.NoError(t, err)
				return
			}
			var got *ServedError
			require.ErrorAs(t, err, &got)
			assert.Equal(t, c.want, got)
		})
	}
}

func Test_Schema_Projected(t *testing.T) {
	items := setupSchemaTable("items", true, "title")
	items.add(&Field{Name: "parent", Type: "relation", Target: "parents"})
	cases := []struct {
		name       string
		allows     []string
		wantTarget string
	}{
		{name: "a relation to a table read", allows: []string{OpRead}, wantTarget: "parents"},
		{name: "a relation to a table without read points at nothing", allows: []string{OpCreate}, wantTarget: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &Schema{Tables: map[string]*Table{"items": items,
				"parents": setupSchemaTable("parents", true, "title")}}
			version := Version{Name: "v1", VersionContent: VersionContent{On: true, Tables: []VersionTable{
				{Name: "items", Table: "items", Allows: Operations(), Fields: []VersionField{
					{Name: "title", Field: "title"}, {Name: "parent", Field: "parent"}}},
				{Name: "parents", Table: "parents", Allows: c.allows, Fields: []VersionField{{Name: "title", Field: "title"}}},
			}}}
			projected := s.Projected(version)
			assert.Equal(t, c.wantTarget, projected.Tables["items"].Field("parent").Target)
		})
	}
}
