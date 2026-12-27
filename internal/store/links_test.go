package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const linksListRule = `/* amer {"tables":{"groups":{"fields":{"members":{"type":"relations","table":"items"}}}}} */`

func Test_Store_Links(t *testing.T) {
	cases := []struct {
		name        string
		extra       []string
		table       string
		wantLink    string
		wantMembers bool
	}{
		{name: "a list gets its link table", table: "groups", wantLink: "_rel_groups_members", wantMembers: true},
		{name: "a list dropped with its field", extra: []string{`/* amer {"tables":{"groups":{"fields":{}}}} */`}, table: "groups"},
		{name: "a list dropped with its table", extra: []string{"DROP TABLE groups;"}},
		{
			name: "a list survives a rebuild of its table",
			extra: []string{
				setupTable("groups_new", "title TEXT") + ";\nINSERT INTO groups_new SELECT * FROM groups;\nDROP TABLE groups;\nALTER TABLE groups_new RENAME TO groups;",
			},
			table: "groups", wantLink: "_rel_groups_members", wantMembers: true,
		},
		{
			name:        "a list follows a rename of its target",
			extra:       []string{"ALTER TABLE items RENAME TO products;\n" + `/* amer {"tables":{"groups":{"fields":{"members":{"type":"relations","table":"products"}}}}} */`},
			table:       "groups",
			wantLink:    "_rel_groups_members",
			wantMembers: true,
		},
		{
			name:        "a list follows a rename of its record table",
			extra:       []string{"ALTER TABLE groups RENAME TO clubs;\n" + `/* amer {"tables":{"clubs":{"fields":{"members":{"type":"relations","table":"items"}}}}} */`},
			table:       "clubs",
			wantLink:    "_rel_clubs_members",
			wantMembers: true,
		},
	}
	base := []string{
		setupTable("items", "title TEXT"),
		setupTable("groups", "title TEXT"),
		linksListRule,
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			first := setupStore(t, setupOptions(dir, setupSeries(base...)))
			i1 := setupCreatedID(t, first, "items", Record{"title": "a"})
			i2 := setupCreatedID(t, first, "items", Record{"title": "b"})
			group := setupCreatedID(t, first, "groups", Record{"members": []string{i1, i2}})
			require.NoError(t, first.Close())

			s := setupStore(t, setupOptions(dir, setupSeries(append(base, c.extra...)...)))
			links := setupIDs(t, s, "SELECT name FROM sqlite_master WHERE type = 'table' AND substr(name, 1, 5) = '_rel_'")
			want := map[string]bool{}
			if c.wantLink != "" {
				want[c.wantLink] = true
			}
			assert.Equal(t, want, links)
			if c.wantMembers {
				assert.Equal(t, []string{i1, i2}, setupGet(t, s, c.table, group)["members"])
			}
		})
	}
}

func Test_Store_ForeignKeyActions(t *testing.T) {
	cases := []struct {
		name   string
		action string
	}{
		{name: "ON DELETE CASCADE is refused", action: "CASCADE"},
		{name: "ON DELETE SET NULL is refused", action: "SET NULL"},
		{name: "ON DELETE SET DEFAULT is refused", action: "SET DEFAULT"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			series := setupSeries(
				setupTable("items", "title TEXT"),
				setupTable("groups", "item_id TEXT REFERENCES items(id) ON DELETE "+c.action),
			)
			_, err := Open(context.Background(), setupOptions(t.TempDir(), series))
			assert.ErrorContains(t, err, `table "groups": a foreign key with ON DELETE CASCADE, SET NULL or SET DEFAULT is refused`)
		})
	}
}
