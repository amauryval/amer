package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_Project_Tightened(t *testing.T) {
	pattern := `/* amer {"tables":{"items":{"fields":{"a":{"type":"text","pattern":"^[0-9]+$"}}}}} */`
	copyInto := func(column string) string {
		return setupTable("rebuild_of_items", "a "+column) +
			";\nINSERT INTO rebuild_of_items (id, created_at, updated_at, _version, a) SELECT id, created_at, updated_at, _version, a FROM items;"
	}
	cases := []struct {
		name    string
		next    string
		wantErr string
	}{
		{name: "a pattern the records break", next: pattern, wantErr: `2 records break "pattern" of items.a`},
		{name: "a maximum the records break", next: `/* amer {"tables":{"items":{"fields":{"a":{"type":"text","max":0}}}}} */`,
			wantErr: `2 records break "max" of items.a`},
		{name: "values the records break", next: `/* amer {"tables":{"items":{"fields":{"a":{"type":"text","values":["1"]}}}}} */`,
			wantErr: `2 records break "values" of items.a`},
		{name: "a required field the records lack", next: copyInto("TEXT NOT NULL"), wantErr: `1 records break "required" of items.a`},
		{name: "a unique field the records repeat", next: copyInto("TEXT UNIQUE"), wantErr: `2 records break "unique" of items.a`},
		{name: "a step repairing the values first passes", next: `UPDATE items SET a = '1' WHERE a = 'x'; ` + pattern},
		{name: "a plain field rename passes",
			next: `ALTER TABLE items RENAME COLUMN a TO b; /* amer {"tables":{"items":{"fields":{"b":{"type":"text"}}}}} */`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before, after := setupProjectSteps(t.TempDir(), map[string]string{firstFile: itemsScript},
				map[string]string{nextFile: c.next})
			s := setupStore(t, before)
			for _, values := range []Record{{"a": "x"}, {"a": "x"}, {}} {
				setupCreate(t, s, "items", values)
			}
			require.NoError(t, s.Close())
			if c.wantErr != "" {
				setupRefusal(t, after, nextFile, c.wantErr)
				assert.Equal(t, 3, setupCount(t, setupStore(t, before), "SELECT count(*) FROM items"))
				return
			}
			assert.Equal(t, 2, setupVersion(t, setupStore(t, after)))
		})
	}
}

func Test_Store_Project_Guards(t *testing.T) {
	cases := []struct {
		name    string
		hooks   []Hook
		next    string
		wantErr string
	}{
		{name: "dropping a table a hook names", hooks: []Hook{{Table: "items"}}, next: "DROP TABLE items;",
			wantErr: "is in use by a hook or a component"},
		{name: "renaming a table a hook names", hooks: []Hook{{Table: "items"}},
			next:    `/* amer {"rename":{"from":"items","to":"others"}} */`,
			wantErr: "is in use by a hook or a component"},
		{name: "changing the columns of a component table", next: "ALTER TABLE lib_items ADD COLUMN n INTEGER;",
			wantErr: "its component alone changes it"},
		{name: "changing the api of a component table passes", next: `/* amer {"tables":{"lib_items":{"api":false}}} */`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before, after := setupProjectSteps(t.TempDir(), map[string]string{firstFile: itemsScript},
				map[string]string{nextFile: c.next}, libSeries)
			require.NoError(t, setupStore(t, before).Close())
			after.Hooks = c.hooks
			if c.wantErr != "" {
				setupRefusal(t, after, nextFile, c.wantErr)
				return
			}
			assert.False(t, setupSchema(setupStore(t, after)).Tables["lib_items"].API)
		})
	}
}
