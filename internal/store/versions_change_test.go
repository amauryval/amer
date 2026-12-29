package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Store_Version_Put(t *testing.T) {
	title := schema.VersionField{Name: "title", Field: "title"}
	cases := []struct {
		name         string
		content      schema.VersionContent
		wantProblems []string
	}{
		{name: "a table name empty", wantProblems: []string{"tables.0.name required"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Table: "items", Fields: []schema.VersionField{title}})},
		{name: "a table name that is no name", wantProblems: []string{"tables.0.name pattern"},
			content: setupContent(setupVersionTable("_items", "items", "title"))},
		{name: "a table name twice", wantProblems: []string{"tables.1.name duplicate"},
			content: setupContent(setupVersionTable("items", "items", "title"), setupVersionTable("items", "parents", "title"))},
		{name: "a table name with capitals", wantProblems: []string{"tables.1.name pattern"},
			content: setupContent(setupVersionTable("items", "items", "title"), setupVersionTable("Items", "parents", "title"))},
		{name: "a table empty", wantProblems: []string{"tables.0.table required"},
			content: setupContent(setupVersionTable("things", "", "title"))},
		{name: "a table absent", wantProblems: []string{"tables.0.table unknown"},
			content: setupContent(setupVersionTable("ghost", "ghost", "title"))},
		{name: "a table twice", wantProblems: []string{"tables.1.table duplicate"},
			content: setupContent(setupVersionTable("items", "items", "title"), setupVersionTable("things", "items", "title"))},
		{name: "a field name empty", wantProblems: []string{"tables.0.fields.0.name required"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Name: "items", Table: "items",
				Fields: []schema.VersionField{{Field: "title"}}})},
		{name: "a field name that is a system name", wantProblems: []string{"tables.0.fields.0.name pattern"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Name: "items", Table: "items",
				Fields: []schema.VersionField{{Name: "_version", Field: "title"}}})},
		{name: "a field name twice", wantProblems: []string{"tables.0.fields.1.name duplicate"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Name: "items", Table: "items",
				Fields: []schema.VersionField{title, {Name: "title", Field: "parent"}}})},
		{name: "a field empty", wantProblems: []string{"tables.0.fields.0.field required"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Name: "items", Table: "items",
				Fields: []schema.VersionField{{Name: "title"}}})},
		{name: "a field absent", wantProblems: []string{"tables.0.fields.0.field unknown"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Name: "items", Table: "items",
				Fields: []schema.VersionField{{Name: "title", Field: "nope"}}})},
		{name: "a field twice", wantProblems: []string{"tables.0.fields.1.field duplicate"},
			content: setupContent(schema.VersionTable{Allows: schema.Operations(), Name: "items", Table: "items",
				Fields: []schema.VersionField{title, {Name: "x", Field: "title"}}})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupCreateVersion(t, s)

			_, err := s.Change(context.Background(), setupVersionChange(setupVersion(t, s), "v1", &c.content, false))

			assert.Equal(t, c.wantProblems, setupInvalidKeys(t, err))
		})
	}
}

func Test_Store_Version_Refused(t *testing.T) {
	cases := []struct {
		name         string
		change       func(tb testing.TB, s *Store) SchemaChange
		wantConflict bool
	}{
		{name: "an unknown version", change: func(tb testing.TB, s *Store) SchemaChange {
			content := setupContent()
			return setupVersionChange(setupVersion(tb, s), "v9", &content, false)
		}},
		{name: "a stale schema version", wantConflict: true, change: func(tb testing.TB, s *Store) SchemaChange {
			content := setupContent()
			return setupVersionChange(setupVersion(tb, s)-1, "v1", &content, false)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupCreateVersion(t, s)

			_, err := s.Change(context.Background(), c.change(t, s))

			if c.wantConflict {
				var conflict *SchemaConflictError
				require.ErrorAs(t, err, &conflict)
				return
			}
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func Test_Store_Version_Unchanged(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupServedBase(t, s)
	setupCreateVersion(t, s)
	before := setupVersion(t, s)
	migrations := setupMigrationRecords(t, s)
	current, _ := setupSchema(s).Named("", "v1")

	assert.Equal(t, before, setupPutVersion(t, s, "v1", current.VersionContent))
	assert.Equal(t, migrations, setupMigrationRecords(t, s))
}

func Test_Store_Version_Follows(t *testing.T) {
	cases := []struct {
		name       string
		off        bool
		change     func(tb testing.TB, version int) SchemaChange
		wantServed *schema.ServedError
		wantTables []schema.VersionTable
	}{
		{name: "a table renamed", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "things", `{"was":"items",`+itemsDefinition[1:])
		}, wantTables: []schema.VersionTable{
			setupVersionTable("items", "things", "title", "parent"),
			setupVersionTable("parents", "parents", "title"),
		}},
		{name: "a field renamed", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items",
				`{"api":true,"fields":[{"name":"titre","was":"title","type":"text"},`+
					`{"name":"parent","type":"relation","table":"parents"}]}`)
		}, wantTables: []schema.VersionTable{
			{Name: "items", Table: "items", Allows: schema.Operations(), Fields: []schema.VersionField{
				{Name: "title", Field: "titre"}, {Name: "parent", Field: "parent"}}},
			setupVersionTable("parents", "parents", "title"),
		}},
		{name: "a table and a field renamed at once", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "things",
				`{"was":"items","api":true,"fields":[{"name":"titre","was":"title","type":"text"},`+
					`{"name":"parent","type":"relation","table":"parents"}]}`)
		}, wantTables: []schema.VersionTable{
			{Name: "items", Table: "things", Allows: schema.Operations(), Fields: []schema.VersionField{
				{Name: "title", Field: "titre"}, {Name: "parent", Field: "parent"}}},
			setupVersionTable("parents", "parents", "title"),
		}},
		{name: "a table a relation points at renamed", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "guardians", `{"was":"parents","api":true,"fields":[{"name":"title","type":"text"}]}`)
		}, wantTables: []schema.VersionTable{
			setupVersionTable("items", "items", "title", "parent"),
			setupVersionTable("parents", "guardians", "title"),
		}},
		{name: "a field added is not served", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"title","type":"text"},`+
				`{"name":"parent","type":"relation","table":"parents"},{"name":"extra","type":"text"}]}`)
		}, wantTables: setupBaseTables()},
		{name: "a table added is not served", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "tags", `{"fields":[{"name":"title","type":"text"}]}`)
		}, wantTables: setupBaseTables()},
		{name: "constraints and indexes change freely", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"title","type":"text",`+
				`"required":true,"unique":true},{"name":"parent","type":"relation","table":"parents"}],`+
				`"indexes":[{"fields":["parent"]}]}`)
		}, wantTables: setupBaseTables()},
		{name: "a served table dropped", change: func(tb testing.TB, version int) SchemaChange {
			return setupDrop(version, "items")
		}, wantServed: &schema.ServedError{Table: "items", Versions: []string{"v1"}}},
		{name: "a served field dropped", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"parent","type":"relation","table":"parents"}]}`)
		}, wantServed: &schema.ServedError{Table: "items", Field: "title", Versions: []string{"v1"}}},
		{name: "a served field retyped", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"title","type":"integer"},`+
				`{"name":"parent","type":"relation","table":"parents"}]}`)
		}, wantServed: &schema.ServedError{Table: "items", Field: "title", Versions: []string{"v1"}}},
		{name: "a served relation pointed at another table", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"title","type":"text"},`+
				`{"name":"parent","type":"relation","table":"items"}]}`)
		}, wantServed: &schema.ServedError{Table: "items", Field: "parent", Versions: []string{"v1"}}},
		{name: "a served field retyped, the version switched off", off: true, change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"title","type":"integer"},`+
				`{"name":"parent","type":"relation","table":"parents"}]}`)
		}, wantServed: &schema.ServedError{Table: "items", Field: "title", Versions: []string{"v1"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupCreateVersion(t, s)
			if c.off {
				setupPutVersion(t, s, "v1", schema.VersionContent{Tables: setupBaseTables()})
			}
			before := setupDescribed(t, s)

			_, err := s.Change(context.Background(), c.change(t, setupVersion(t, s)))

			if c.wantServed != nil {
				var served *schema.ServedError
				require.ErrorAs(t, err, &served)
				assert.Equal(t, c.wantServed, served)
				assert.Equal(t, before, setupDescribed(t, s))
				return
			}
			require.NoError(t, err)
			version, _ := setupSchema(s).Named("", "v1")
			assert.Equal(t, c.wantTables, version.Tables)
		})
	}
}

func Test_Store_Version_Freed(t *testing.T) {
	cases := []struct {
		name  string
		steps func(tb testing.TB, s *Store)
	}{
		{name: "the version deleted", steps: func(tb testing.TB, s *Store) {
			setupDropVersion(tb, s, "v1")
		}},
		{name: "the version let go of the table", steps: func(tb testing.TB, s *Store) {
			setupPutVersion(tb, s, "v1", setupContent(setupVersionTable("parents", "parents", "title")))
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupCreateVersion(t, s)
			c.steps(t, s)

			_, err := s.Change(context.Background(), setupPutJSON(t, setupVersion(t, s), "items",
				`{"api":true,"fields":[{"name":"title","type":"integer"},`+
					`{"name":"parent","type":"relation","table":"parents"}]}`))

			require.NoError(t, err)
		})
	}
}
