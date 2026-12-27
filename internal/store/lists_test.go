package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setupParents(tb testing.TB, s *Store) []string {
	tb.Helper()
	return []string{
		setupCreatedID(tb, s, "parents", Record{"title": "p"}),
		setupCreatedID(tb, s, "parents", Record{"title": "q"}),
	}
}

func Test_Tx_Lists_Order(t *testing.T) {
	cases := []struct {
		name   string
		pick   []int
		asAny  bool
		absent bool
	}{
		{name: "a list is kept in order", pick: []int{1, 0}},
		{name: "a list given as any is kept in order", pick: []int{1, 0}, asAny: true},
		{name: "a list left out is empty", absent: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupTreeStore(t)
			ids := setupParents(t, s)
			values := Record{"title": "a"}
			want := []string{}
			for _, i := range c.pick {
				want = append(want, ids[i])
			}
			if !c.absent {
				list := make([]any, len(c.pick))
				for i, p := range c.pick {
					list[i] = ids[p]
				}
				if c.asAny {
					values["tags"] = list
				} else {
					values["tags"] = want
				}
			}
			stored := setupCreate(t, s, "items", values)
			assert.Equal(t, want, stored["tags"])
			assert.Equal(t, want, setupGet(t, s, "items", stored[columnID].(string))["tags"])
		})
	}
}

func Test_Tx_Lists_Hooks(t *testing.T) {
	var before, after any
	s := setupTreeStore(t,
		Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
			if change.Op == Create {
				before = change.After["tags"]
			}
			return nil
		}},
		Hook{Table: "items", After: func(_ context.Context, change Change) error {
			if change.Op == Create {
				after = change.After["tags"]
			}
			return nil
		}},
	)
	ids := setupParents(t, s)
	setupCreate(t, s, "items", Record{"title": "a", "tags": []string{ids[1], ids[0]}})
	assert.Equal(t, []string{ids[1], ids[0]}, before)
	assert.Equal(t, []string{ids[1], ids[0]}, after)
}

func Test_Tx_Lists_Change(t *testing.T) {
	s := setupTreeStore(t)
	ids := setupParents(t, s)
	item := setupCreatedID(t, s, "items", Record{"title": "a", "tags": []string{ids[0]}})
	t.Run("a list change alone adds one version", func(t *testing.T) {
		setupWrite(t, s, func(tx *Tx) error {
			_, err := tx.Update("items", item, 0, Record{"tags": []string{ids[1]}})
			return err
		})
		stored := setupGet(t, s, "items", item)
		assert.Equal(t, []string{ids[1]}, stored["tags"])
		assert.Equal(t, int64(2), stored["_version"])
	})
	t.Run("an identical list leaves its rows untouched", func(t *testing.T) {
		before := setupCount(t, s, "SELECT coalesce(max(rowid), 0) FROM _rel_items_tags")
		setupWrite(t, s, func(tx *Tx) error {
			_, err := tx.Update("items", item, 0, Record{"tags": []string{ids[1]}})
			return err
		})
		assert.Equal(t, before, setupCount(t, s, "SELECT coalesce(max(rowid), 0) FROM _rel_items_tags"))
	})
}

func Test_Tx_Serve(t *testing.T) {
	s := setupTreeStore(t)
	stored := setupCreate(t, s, "flags", Record{"flag": true, "doc": json.RawMessage(`{ "a" : 1 }`)})
	assert.Equal(t, true, stored["flag"])
	assert.Equal(t, json.RawMessage(`{"a":1}`), stored["doc"])
	got := setupGet(t, s, "flags", stored[columnID].(string))
	assert.Equal(t, true, got["flag"])
	assert.Equal(t, json.RawMessage(`{"a":1}`), got["doc"])
}
