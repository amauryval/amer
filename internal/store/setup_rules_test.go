package store

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const treeRules = `/* amer {"tables":{` +
	`"items":{"fields":{"title":{"type":"text","pattern":"[a-z]+"},` +
	`"parent_id":{"type":"relation","table":"parents","on_delete":"cascade"},` +
	`"other_id":{"type":"relation","table":"parents","on_delete":"empty"},` +
	`"alt_id":{"type":"relation","table":"parents","on_delete":"empty"},` +
	`"tags":{"type":"relations","table":"parents"}}},` +
	`"notes":{"fields":{"item_id":{"type":"relation","table":"items"}}},` +
	`"groups":{"fields":{"members":{"type":"relations","table":"items","on_delete":"empty"}}},` +
	`"nodes":{"fields":{"parent_id":{"type":"relation","table":"nodes","on_delete":"cascade"},` +
	`"links":{"type":"relations","table":"nodes","on_delete":"cascade"}}},` +
	`"flags":{"fields":{"flag":{"type":"boolean"},"doc":{"type":"json"}}}}} */`

func setupTreeScripts() []string {
	return []string{
		setupTable("parents", "title TEXT"),
		setupTable("items", "title TEXT NOT NULL", "body TEXT", "code TEXT UNIQUE",
			"parent_id TEXT REFERENCES parents(id)", "other_id TEXT REFERENCES parents(id)", "alt_id TEXT REFERENCES parents(id)"),
		setupTable("notes", "item_id TEXT REFERENCES items(id)"),
		setupTable("groups", "title TEXT"),
		setupTable("nodes", "parent_id TEXT REFERENCES nodes(id)"),
		setupTable("flags", "flag INTEGER", "doc TEXT"),
	}
}

func setupTreeSeries() Series {
	return setupSeries(append(setupTreeScripts(), treeRules)...)
}

func setupTreeStore(tb testing.TB, hooks ...Hook) *Store {
	tb.Helper()
	opts := setupOptions(tb.TempDir(), setupTreeSeries())
	opts.Hooks = hooks
	return setupStore(tb, opts)
}

func setupComponent(name string, scripts ...string) Series {
	s := setupSeries(scripts...)
	s.Component = name
	return s
}

func setupCreatedID(tb testing.TB, s *Store, table string, values Record) string {
	tb.Helper()
	return setupCreate(tb, s, table, values)[columnID].(string)
}

func setupUnruledRecord(tb testing.TB, values Record) (*Store, string) {
	tb.Helper()
	dir := tb.TempDir()
	first := setupStore(tb, setupOptions(dir, setupSeries(setupTreeScripts()...)))
	id := setupCreatedID(tb, first, "items", values)
	require.NoError(tb, first.Close())
	return setupStore(tb, setupOptions(dir, setupTreeSeries())), id
}
