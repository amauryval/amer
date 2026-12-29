package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupSchemaTable(name string, api bool, fields ...string) *Table {
	table := &Table{Name: name, API: api, byName: map[string]*Field{}}
	for _, field := range fields {
		table.add(&Field{Name: field, Type: "text"})
	}
	return table
}

func setupProblemKeys(problems []Problem) []string {
	var keys []string
	for _, p := range problems {
		keys = append(keys, p.Path+" "+p.Code)
	}
	return keys
}

func Test_VersionName(t *testing.T) {
	cases := []struct {
		name   string
		number int
		want   string
	}{
		{name: "the first", number: 1, want: "v1"},
		{name: "a later one", number: 12, want: "v12"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, VersionName(c.number))
		})
	}
}

func Test_VersionNumber(t *testing.T) {
	cases := []struct {
		name       string
		version    string
		wantNumber int
		wantKnown  bool
	}{
		{name: "a name", version: "v1", wantNumber: 1, wantKnown: true},
		{name: "the largest number", version: "v123456789", wantNumber: 123456789, wantKnown: true},
		{name: "zero", version: "v0"},
		{name: "a leading zero", version: "v01"},
		{name: "more digits than allowed", version: "v1234567890"},
		{name: "no letter", version: "1"},
		{name: "no number", version: "v"},
		{name: "a letter after the number", version: "v1a"},
		{name: "another letter", version: "x1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			number, known := VersionNumber(c.version)
			assert.Equal(t, c.wantKnown, known)
			assert.Equal(t, c.wantNumber, number)
		})
	}
}

func Test_DecodeVersionTables(t *testing.T) {
	cases := []struct {
		name       string
		data       string
		wantTables []VersionTable
		wantErr    bool
	}{
		{name: "a table with its fields", data: `[{"name":"items","table":"items",` +
			`"fields":[{"name":"title","field":"title"}]}]`,
			wantTables: []VersionTable{{Name: "items", Table: "items",
				Fields: []VersionField{{Name: "title", Field: "title"}}}}},
		{name: "a table without fields", data: `[{"name":"items","table":"items"}]`,
			wantTables: []VersionTable{{Name: "items", Table: "items", Fields: []VersionField{}}}},
		{name: "null is no table", data: `null`, wantTables: []VersionTable{}},
		{name: "an unknown key", data: `[{"name":"items","table":"items","extra":1}]`, wantErr: true},
		{name: "data after the list", data: `[] []`, wantErr: true},
		{name: "an object instead of a list", data: `{}`, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tables, err := DecodeVersionTables([]byte(c.data))
			if c.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantTables, tables)
		})
	}
}

func Test_Schema_APIVersion(t *testing.T) {
	s := &Schema{Versions: []Version{
		{Name: "v1", VersionContent: VersionContent{On: true}},
		{Name: "v2"},
	}}
	cases := []struct {
		name      string
		version   string
		wantOn    bool
		wantKnown bool
	}{
		{name: "a version on", version: "v1", wantOn: true, wantKnown: true},
		{name: "a version off", version: "v2", wantKnown: true},
		{name: "an unknown version", version: "v3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			version, known := s.APIVersion(c.version)
			assert.Equal(t, c.wantKnown, known)
			assert.Equal(t, c.wantOn, version.On)
		})
	}
}

func Test_Generate_Version(t *testing.T) {
	tables := map[string]Existing{
		"items": {Table: setupSchemaTable("items", true, "title")},
		"notes": {Table: setupSchemaTable("notes", false, "title")},
	}
	served := []VersionTable{{Name: "items", Table: "items", Fields: []VersionField{{Name: "title", Field: "title"}}}}
	cases := []struct {
		name         string
		versions     []Version
		last         int
		change       VersionChange
		wantCreated  string
		wantVersions map[string]*VersionContent
		wantProblems []string
	}{
		{name: "created from the tables served", change: VersionChange{}, wantCreated: "v1",
			wantVersions: map[string]*VersionContent{"v1": {On: true, Tables: served}}},
		{name: "created after the last number", last: 2, change: VersionChange{}, wantCreated: "v3",
			wantVersions: map[string]*VersionContent{"v3": {On: true, Tables: served}}},
		{name: "put with the same content", versions: []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: served}}},
			last: 1, change: VersionChange{Name: "v1", Put: &VersionContent{On: true, Tables: served}}},
		{name: "put with an unknown table", versions: []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: served}}},
			last: 1, change: VersionChange{Name: "v1", Put: &VersionContent{On: true,
				Tables: []VersionTable{{Name: "ghost", Table: "ghost"}}}},
			wantProblems: []string{"tables.0.table unknown"}},
		{name: "put changed", versions: []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: served}}},
			last: 1, change: VersionChange{Name: "v1", Put: &VersionContent{Tables: served}},
			wantVersions: map[string]*VersionContent{"v1": {Tables: served}}},
		{name: "dropped", versions: []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: served}}},
			last: 1, change: VersionChange{Name: "v1", Drop: true},
			wantVersions: map[string]*VersionContent{"v1": nil}},
		{name: "put without content", versions: []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: served}}},
			last: 1, change: VersionChange{Name: "v1"}, wantProblems: []string{"tables required"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(Instance{Tables: tables, Versions: c.versions, LastVersion: c.last},
				Change{API: &c.change})
			require.NoError(t, err)
			assert.Equal(t, c.wantProblems, setupProblemKeys(problems))
			var created string
			var versions map[string]*VersionContent
			if effect != nil {
				created = effect.Created
				if effect.Block != nil {
					versions = effect.Block.Versions()
				}
			}
			assert.Equal(t, c.wantCreated, created)
			assert.Equal(t, c.wantVersions, versions)
		})
	}
}

func Test_Generate_Served(t *testing.T) {
	items := []VersionTable{{Name: "items", Table: "items", Fields: []VersionField{{Name: "title", Field: "title"}}}}
	versions := []Version{
		{Name: "v1", VersionContent: VersionContent{On: true, Tables: items}},
		{Name: "v2", VersionContent: VersionContent{Tables: items}},
	}
	tables := map[string]Existing{
		"items": {Table: setupSchemaTable("items", true, "title")},
		"notes": {Table: setupSchemaTable("notes", false, "title")},
	}
	servedBy := []string{"v1", "v2"}
	cases := []struct {
		name         string
		change       Change
		wantServed   *ServedError
		wantVersions map[string]*VersionContent
	}{
		{name: "a served table dropped", change: Change{Table: "items", Drop: true},
			wantServed: &ServedError{Table: "items", Versions: servedBy}},
		{name: "a served field dropped", change: Change{Table: "items", Put: setupDefinition(t, `{"fields":[]}`)},
			wantServed: &ServedError{Table: "items", Field: "title", Versions: servedBy}},
		{name: "a served field retyped", change: Change{Table: "items",
			Put: setupDefinition(t, `{"fields":[{"name":"title","type":"integer"}]}`)},
			wantServed: &ServedError{Table: "items", Field: "title", Versions: servedBy}},
		{name: "a served field kept as it is", change: Change{Table: "items",
			Put: setupDefinition(t, `{"fields":[{"name":"title","type":"text"}]}`)},
			wantVersions: map[string]*VersionContent{}},
		{name: "a served table renamed", change: Change{Table: "things",
			Put: setupDefinition(t, `{"was":"items","fields":[{"name":"title","type":"text"}]}`)},
			wantVersions: map[string]*VersionContent{
				"v1": {On: true, Tables: []VersionTable{{Name: "items", Table: "things", Fields: items[0].Fields}}},
				"v2": {Tables: []VersionTable{{Name: "items", Table: "things", Fields: items[0].Fields}}},
			}},
		{name: "an unserved table dropped", change: Change{Table: "notes", Drop: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, _, err := Generate(Instance{Tables: tables, Versions: versions, LastVersion: 2}, c.change)
			if c.wantServed != nil {
				var served *ServedError
				require.ErrorAs(t, err, &served)
				assert.Equal(t, c.wantServed, served)
				return
			}
			require.NoError(t, err)
			var got map[string]*VersionContent
			if effect.Block != nil {
				got = effect.Block.Versions()
			}
			assert.Equal(t, c.wantVersions, got)
		})
	}
}

func Test_CheckServed(t *testing.T) {
	served := []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: []VersionTable{
		{Name: "items", Table: "items", Fields: []VersionField{{Name: "title", Field: "title"}}},
	}}}}
	retyped := setupSchemaTable("items", true, "title")
	retyped.Field("title").Type = "integer"
	cases := []struct {
		name   string
		after  *Schema
		rename *TableRename
		want   *ServedError
	}{
		{name: "nothing changed", after: &Schema{Tables: map[string]*Table{
			"items": setupSchemaTable("items", true, "title")}, Versions: served}},
		{name: "a served field removed", after: &Schema{Tables: map[string]*Table{
			"items": setupSchemaTable("items", true)}, Versions: served},
			want: &ServedError{Table: "items", Field: "title", Versions: []string{"v1"}}},
		{name: "a served field retyped", after: &Schema{Tables: map[string]*Table{
			"items": retyped}, Versions: served},
			want: &ServedError{Table: "items", Field: "title", Versions: []string{"v1"}}},
		{name: "a served table renamed with its version", rename: &TableRename{From: "items", To: "things"},
			after: &Schema{Tables: map[string]*Table{"things": setupSchemaTable("things", true, "title")},
				Versions: []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: []VersionTable{
					{Name: "items", Table: "things", Fields: []VersionField{{Name: "title", Field: "title"}}},
				}}}}}},
		{name: "a served table renamed without its version", rename: &TableRename{From: "items", To: "things"},
			after: &Schema{Tables: map[string]*Table{"things": setupSchemaTable("things", true, "title")},
				Versions: served},
			want: &ServedError{Table: "items", Versions: []string{"v1"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := &Schema{Tables: map[string]*Table{"items": setupSchemaTable("items", true, "title")},
				Versions: served}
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
