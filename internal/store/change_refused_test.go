package store

import (
	"context"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_Change_Stale(t *testing.T) {
	_, s := setupItemsStore(t)
	change := setupPut(t, 0, "items", fieldTitle, fieldNumber)

	_, err := s.Change(context.Background(), change)

	var stale *SchemaConflictError
	require.ErrorAs(t, err, &stale)
	assert.Equal(t, 1, stale.Current)
	_, err = s.Plan(context.Background(), change)
	require.ErrorAs(t, err, &stale)
}

func Test_Store_Change_InUse(t *testing.T) {
	opts := setupOptions(t.TempDir(), setupSeries(setupTable("items", "title TEXT")))
	opts.Hooks = []Hook{{Table: "items"}}
	s := setupStore(t, opts)

	_, err := s.Change(context.Background(), setupDrop(1, "items"))

	var inUse *InUseError
	require.ErrorAs(t, err, &inUse)
	assert.Equal(t, "items", inUse.Table)
}

func Test_Store_Change_Drop(t *testing.T) {
	cases := []struct {
		name        string
		table       string
		wantTable   string
		wantField   string
		wantUnknown bool
	}{
		{name: "a table another one points at is refused", table: "parents", wantTable: "items", wantField: "parent"},
		{name: "a table pointing at itself is dropped", table: "nodes"},
		{name: "an unknown table is refused", table: "nope", wantUnknown: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "parents", fieldTitle)
			setupApply(t, s, "items", fieldTitle, setupRelationField("parent", "parents"))
			setupApply(t, s, "nodes", fieldTitle, setupRelationField("parent", "nodes"))

			planned, err := s.Plan(context.Background(), setupDrop(setupVersion(t, s), c.table))

			switch {
			case c.wantUnknown:
				assert.ErrorIs(t, err, ErrNoTable)
			case c.wantTable != "":
				var referenced *ReferencedError
				require.ErrorAs(t, err, &referenced)
				assert.Equal(t, ReferencedError{Table: c.wantTable, Field: c.wantField}, *referenced)
			default:
				require.NoError(t, err)
				assert.True(t, planned.Changes)
			}
		})
	}
}

func Test_Store_Change_Unsupported(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
		field  string
	}{
		{name: "a field made a list", before: fieldTitle, after: setupListField("title", "tags"), field: "title"},
		{name: "a list made a field", before: setupListField("labels", "tags"),
			after: `{"name":"labels","type":"text"}`, field: "labels"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "tags", fieldTitle)
			setupApply(t, s, "items", c.before)

			_, err := s.Change(context.Background(), setupPut(t, setupVersion(t, s), "items", c.after))

			var unsupported *schema.UnsupportedError
			require.ErrorAs(t, err, &unsupported)
			assert.Equal(t, "items", unsupported.Table)
			assert.Equal(t, c.field, unsupported.Field)
		})
	}
}

func Test_Store_Change_Component(t *testing.T) {
	cases := []struct {
		name        string
		drop        bool
		definition  string
		wantInvalid bool
	}{
		{name: "a drop is refused", drop: true},
		{name: "a field change is refused", definition: `{"fields":[{"name":"title","type":"text","max":3}]}`},
		{name: "an index change is refused", definition: `{"fields":[{"name":"title","type":"text"}],"indexes":[{"fields":["title"]}]}`},
		{name: "an invalid definition is reported first", definition: `{"fields":[{"name":"Bad","type":"text"}]}`, wantInvalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			opts.Series = []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"))}
			s := setupStore(t, opts)
			change := setupDrop(setupVersion(t, s), "lib_items")
			if !c.drop {
				change = setupPutJSON(t, setupVersion(t, s), "lib_items", c.definition)
			}

			_, err := s.Change(context.Background(), change)

			if c.wantInvalid {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				return
			}
			var component *schema.ComponentTableError
			require.ErrorAs(t, err, &component)
			assert.Equal(t, "lib_items", component.Table)
		})
	}
}

func Test_Store_Change_ComponentAPI(t *testing.T) {
	opts := setupChangeOptions(t)
	opts.Series = []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"))}
	s := setupStore(t, opts)
	change := setupMutated(t, s, "lib_items", func(d *schema.Definition) {
		d.API = true
		d.Public = &schema.PublicDefinition{Fields: []string{"title"}}
	})

	setupChanged(t, s, change)

	assert.True(t, setupDescribed(t, s).Tables["lib_items"].API)
}
