package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	renamedCount = `{"name":"n","type":"integer"}`
	renamedRest  = `"indexes":[{"fields":["title","n"]}],"api":true,"public":{"fields":["title"],"where":{"title":"a"}}`
)

// setupRenamed gives the definition of a table with an index, a relation and a list to itself, a
// list to tags, served in part.
func setupRenamed(self, count, was string) string {
	definition := `{"fields":[{"name":"title","type":"text","unique":true},` + count + `,` +
		setupRelationField("parent", self) + `,` + setupListField("others", self) + `,` + setupListField("tags", "tags") + `],` + renamedRest
	if was != "" {
		definition += `,"was":"` + was + `"`
	}
	return definition + `}`
}

func setupRenameStore(t *testing.T) (opts Options, s *Store, item, link string) {
	t.Helper()
	opts = setupChangeOptions(t)
	s = setupStore(t, opts)
	setupApply(t, s, "tags", fieldTitle)
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "items", setupRenamed("items", renamedCount, "")))
	setupApply(t, s, "links", setupRelationField("item", "items"), setupListField("items", "items"))
	tag := setupCreatedID(t, s, "tags", Record{"title": "red"})
	first := setupCreatedID(t, s, "items", Record{"title": "a", "n": 1})
	item = setupCreatedID(t, s, "items", Record{"title": "b", "n": 2, "parent": first, "others": []string{first}, "tags": []string{tag}})
	link = setupCreatedID(t, s, "links", Record{"item": item, "items": []string{item, first}})
	return opts, s, item, link
}

func Test_Store_Change_Rename(t *testing.T) {
	cases := []struct {
		name  string
		self  string
		count string
		wantN any
	}{
		{name: "alone", self: "things", count: renamedCount, wantN: int64(2)},
		{name: "its relation to itself under the former name", self: "items", count: renamedCount, wantN: int64(2)},
		{name: "with a field of another type", self: "things", count: `{"name":"n","type":"text"}`, wantN: "2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts, s, item, link := setupRenameStore(t)
			before, linked, version := setupGet(t, s, "items", item), setupGet(t, s, "links", link), setupVersion(t, s)
			served := setupDescribed(t, s).Tables["items"]
			change := setupPutJSON(t, version, "things", setupRenamed(c.self, c.count, "items"))
			assert.True(t, setupPlanned(t, s, change).Changes)

			assert.Equal(t, version+1, setupChanged(t, s, change))

			require.NoError(t, s.Close())
			s = setupStore(t, opts)
			before["n"] = c.wantN
			assert.Equal(t, before, setupGet(t, s, "things", item))
			assert.Equal(t, linked, setupGet(t, s, "links", link))
			described := setupDescribed(t, s)
			assert.NotContains(t, described.Tables, "items")
			assert.Equal(t, served.Public, described.Tables["things"].Public)
			assert.Equal(t, served.Indexes, described.Tables["things"].Indexes)
			assert.True(t, described.Tables["things"].API)
			for _, field := range described.Tables["links"].Fields {
				assert.Equal(t, "things", field.Table, field.Name)
			}
			assert.Equal(t, "ok", setupIntegrity(t, s))
		})
	}
}

func Test_Store_Change_Rename_FreesItsName(t *testing.T) {
	_, s, item, _ := setupRenameStore(t)
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "things", setupRenamed("things", renamedCount, "items")))

	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "items", setupRenamed("items", renamedCount, "")))
	setupChanged(t, s, setupDrop(setupVersion(t, s), "items"))
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "items", setupRenamed("items", renamedCount, "things")))

	assert.Equal(t, "b", setupGet(t, s, "items", item)["title"])
	assert.Zero(t, setupCount(t, s, "SELECT count(*) FROM sqlite_schema WHERE name LIKE '%things%' OR sql LIKE '%things%'"))
}

func Test_Store_Change_Rename_InUse(t *testing.T) {
	cases := []struct {
		name string
		opts func(Options) Options
	}{
		{name: "a hook names it", opts: func(o Options) Options { o.Hooks = []Hook{{Table: "items"}}; return o }},
		{name: "the table of a component references it", opts: func(o Options) Options {
			o.Series = append(o.Series, setupComponent("shop", setupTable("shop_orders", "item TEXT REFERENCES items(id)")))
			return o
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			s := setupStore(t, opts)
			setupApply(t, s, "items", fieldTitle)
			require.NoError(t, s.Close())
			s = setupStore(t, c.opts(opts))

			_, err := s.Plan(context.Background(), setupPutJSON(t, setupVersion(t, s), "things", `{"was":"items","fields":[]}`))

			var inUse *InUseError
			require.ErrorAs(t, err, &inUse)
			assert.Equal(t, "items", inUse.Table)
		})
	}
}
