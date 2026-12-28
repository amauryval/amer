package store

import (
	"context"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupItemsStore(tb testing.TB) (Options, *Store) {
	tb.Helper()
	opts := setupChangeOptions(tb)
	s := setupStore(tb, opts)
	setupApply(tb, s, "items", fieldTitle)
	return opts, s
}

func Test_Store_Change_Versions(t *testing.T) {
	_, s := setupItemsStore(t)
	same := setupPut(t, 1, "items", fieldTitle)

	assert.False(t, setupPlanned(t, s, same).Changes)
	assert.Equal(t, 1, setupChanged(t, s, same))
	assert.Equal(t, 2, setupChanged(t, s, setupPut(t, 1, "items", fieldTitle, fieldNumber)))
	assert.Equal(t, 3, setupChanged(t, s, setupDrop(2, "items")))
}

func Test_Store_Change_Restart(t *testing.T) {
	opts, s := setupItemsStore(t)
	setupChanged(t, s, setupPutJSON(t, 1, "items", `{"fields":[{"name":"title","type":"text","max":3},`+
		`{"name":"seen","type":"instant"}],"api":true,"public":{"fields":["title"],"where":{"title":"a"}}}`))
	setupChanged(t, s, SchemaChange{Change: schema.Change{Function: "contact", Access: schema.FunctionAccess{Roles: []string{"editor"}}}, Version: 2})
	want := setupDescribed(t, s)
	require.NoError(t, s.Close())

	again := setupStore(t, opts)

	assert.Equal(t, want, setupDescribed(t, again))
	assert.Equal(t, map[string]schema.FunctionAccess{"contact": {Roles: []string{"editor"}}}, setupSchema(again).Functions)
}

func Test_Store_Change_Served(t *testing.T) {
	_, s := setupItemsStore(t)
	id := setupCreatedID(t, s, "items", Record{"title": "x"})
	assert.Equal(t, "x", setupGet(t, s, "items", id)["title"])

	setupApply(t, s, "items", fieldTitle, fieldNumber)
	id = setupCreatedID(t, s, "items", Record{"title": "y", "n": 4})

	assert.Equal(t, int64(4), setupGet(t, s, "items", id)["n"])
}

func Test_Store_Change_Failed(t *testing.T) {
	cases := []struct {
		name   string
		script string
	}{
		{name: "a statement failing after another", script: `ALTER TABLE items ADD COLUMN n INTEGER; nonsense;`},
		{name: "rules that do not fit the tables",
			script: `ALTER TABLE items ADD COLUMN n INTEGER; /* amer {"tables":{"items":{"fields":{"zz":{"type":"text"}}}}} */`},
		{name: "a foreign key pointing at nothing", script: `ALTER TABLE items ADD COLUMN n TEXT REFERENCES items(id); UPDATE items SET n = 'zz';`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, s := setupItemsStore(t)
			id := setupCreatedID(t, s, "items", Record{"title": "x"})
			before := setupDescribed(t, s)

			require.Error(t, applyScript(s, c.script))

			assert.Equal(t, before, setupDescribed(t, s))
			assert.Equal(t, "x", setupGet(t, s, "items", id)["title"])
			assertPragmas(t, s, []pragmaCase{{pragma: "foreign_keys", want: "1"}})
			setupApply(t, s, "items", fieldTitle, fieldNumber)
		})
	}
}

func Test_Store_Plan(t *testing.T) {
	cases := []struct {
		name     string
		drop     bool
		wantLost map[string]int
	}{
		{name: "a new table loses nothing", wantLost: map[string]int{}},
		{name: "a dropped table counts its records", drop: true, wantLost: map[string]int{"items": 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, s := setupItemsStore(t)
			setupCreatedID(t, s, "items", Record{"title": "a"})
			setupCreatedID(t, s, "items", Record{"title": "b"})
			before := setupDescribed(t, s)
			change := setupPut(t, 1, "parents", fieldTitle)
			if c.drop {
				change = setupDrop(1, "items")
			}

			planned := setupPlanned(t, s, change)

			assert.True(t, planned.Changes)
			assert.Equal(t, c.wantLost, planned.Lost)
			assert.Equal(t, before, setupDescribed(t, s))
		})
	}
}

func Test_Store_Layers(t *testing.T) {
	const open = `/* amer {"tables":{"lib_items":{"api":true,"public":{"fields":["title"]}}},"functions":{"f":{"public":true}}} */`
	first := []string{setupTable("lib_items", "title TEXT") + ";\n" + open}
	cases := []struct {
		name string
		next string
	}{
		{name: "what the administrator closed stays closed after a restart"},
		{name: "and after a later file of the component opens it again", next: open},
		{name: "and when a later file makes the table again", next: "DROP TABLE lib_items; " + first[0]},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupOptions(dir, setupComponent("lib", first...)))
			require.True(t, setupSchema(s).Tables["lib_items"].API)
			require.Contains(t, setupSchema(s).Functions, "f")
			setupChanged(t, s, setupPutJSON(t, 1, "lib_items", `{"fields":[{"name":"title","type":"text"}]}`))
			setupChanged(t, s, SchemaChange{Change: schema.Change{Function: "f"}, Version: 2})
			require.NoError(t, s.Close())
			scripts := first
			if c.next != "" {
				scripts = append(scripts[:1:1], c.next)
			}

			again := setupStore(t, setupOptions(dir, setupComponent("lib", scripts...)))

			table := setupSchema(again).Tables["lib_items"]
			assert.False(t, table.API)
			assert.Nil(t, table.Public)
			assert.Empty(t, setupSchema(again).Functions)
		})
	}
}

func Test_ReadSchema(t *testing.T) {
	opts, s := setupItemsStore(t)
	read := func() []string {
		current, err := ReadSchema(context.Background(), opts.Dir)
		require.NoError(t, err)
		var names []string
		for _, field := range current.Tables["items"].Fields {
			names = append(names, field.Name)
		}
		return names
	}
	assert.Equal(t, []string{"title"}, read(), "while the instance runs")
	setupApply(t, s, "items", fieldTitle, fieldNumber)
	assert.Equal(t, []string{"title", "n"}, read(), "after a change")
	require.NoError(t, s.Close())
	assert.Equal(t, []string{"title", "n"}, read(), "once it is stopped")

	empty := t.TempDir()
	_, err := ReadSchema(context.Background(), empty)
	assert.ErrorContains(t, err, "no database to read")
	assert.NoFileExists(t, empty+"/"+databaseFile)
}
