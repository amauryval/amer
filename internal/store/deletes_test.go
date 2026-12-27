package store

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRowCounts(tb testing.TB, s *Store) map[string]int {
	tb.Helper()
	counts := map[string]int{}
	for _, table := range []string{"parents", "items", "notes", "groups", "nodes"} {
		counts[table] = setupCount(tb, s, "SELECT count(*) FROM "+table)
	}
	return counts
}

func setupDelete(tb testing.TB, s *Store, table, id string) error {
	tb.Helper()
	return s.Write(context.Background(), func(tx *Tx) error {
		return tx.Delete(table, id, 0)
	})
}

func Test_Tx_Delete_Refused(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(t *testing.T, s *Store) (string, string)
	}{
		{
			name: "a relation refusing the delete",
			prepare: func(t *testing.T, s *Store) (string, string) {
				item := setupCreatedID(t, s, "items", Record{"title": "a"})
				setupCreate(t, s, "notes", Record{"item_id": item})
				return "items", item
			},
		},
		{
			name: "a refusal deep in a cascade",
			prepare: func(t *testing.T, s *Store) (string, string) {
				parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
				item := setupCreatedID(t, s, "items", Record{"title": "a", "parent_id": parent})
				setupCreate(t, s, "notes", Record{"item_id": item})
				return "parents", parent
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupTreeStore(t)
			table, id := c.prepare(t, s)
			before := setupRowCounts(t, s)
			err := setupDelete(t, s, table, id)
			var referenced *ReferencedError
			require.ErrorAs(t, err, &referenced)
			assert.ErrorIs(t, err, ErrConstraint)
			assert.Equal(t, "notes", referenced.Table)
			assert.Equal(t, "item_id", referenced.Field)
			assert.Equal(t, before, setupRowCounts(t, s))
		})
	}
}

func Test_Tx_Delete_Cascade(t *testing.T) {
	cases := []struct {
		name       string
		prepare    func(t *testing.T, s *Store) (string, string)
		wantRows   map[string]int
		wantBefore int
		wantAfter  int
	}{
		{
			name: "a relation cascades to the records pointing at the one deleted",
			prepare: func(t *testing.T, s *Store) (string, string) {
				parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
				setupCreate(t, s, "items", Record{"title": "a", "parent_id": parent})
				setupCreate(t, s, "items", Record{"title": "b"})
				return "parents", parent
			},
			wantRows:   map[string]int{"parents": 0, "items": 1},
			wantBefore: 1,
			wantAfter:  1,
		},
		{
			name: "a list cascades to the records listing the one deleted",
			prepare: func(t *testing.T, s *Store) (string, string) {
				node := setupCreatedID(t, s, "nodes", Record{})
				setupCreate(t, s, "nodes", Record{"links": []string{node}})
				return "nodes", node
			},
			wantRows: map[string]int{"nodes": 0},
		},
		{
			name: "a self reference cascades",
			prepare: func(t *testing.T, s *Store) (string, string) {
				setupCreate(t, s, "nodes", Record{"id": testUUIDv7, "parent_id": testUUIDv7})
				return "nodes", testUUIDv7
			},
			wantRows: map[string]int{"nodes": 0},
		},
		{
			name: "a cycle ends",
			prepare: func(t *testing.T, s *Store) (string, string) {
				a := setupCreatedID(t, s, "nodes", Record{})
				b := setupCreatedID(t, s, "nodes", Record{"parent_id": a})
				setupWrite(t, s, func(tx *Tx) error {
					_, err := tx.Update("nodes", a, 0, Record{"parent_id": b})
					return err
				})
				return "nodes", a
			},
			wantRows: map[string]int{"nodes": 0},
		},
		{
			name: "a chain of 20 cascades",
			prepare: func(t *testing.T, s *Store) (string, string) {
				root := setupCreatedID(t, s, "nodes", Record{})
				parent := root
				for range 19 {
					parent = setupCreatedID(t, s, "nodes", Record{"parent_id": parent})
				}
				return "nodes", root
			},
			wantRows: map[string]int{"nodes": 0},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var befores, afters int
			s := setupTreeStore(t,
				Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
					if change.Op == Delete {
						befores++
					}
					return nil
				}},
				Hook{Table: "items", After: func(_ context.Context, change Change) error {
					if change.Op == Delete {
						afters++
					}
					return nil
				}},
			)
			table, id := c.prepare(t, s)
			require.NoError(t, setupDelete(t, s, table, id))
			counts := setupRowCounts(t, s)
			for name, want := range c.wantRows {
				assert.Equal(t, want, counts[name], name)
			}
			assert.Equal(t, c.wantBefore, befores)
			assert.Equal(t, c.wantAfter, afters)
		})
	}
}

func Test_Tx_Delete_HookRefused(t *testing.T) {
	refusal := errors.New("kept")
	s := setupTreeStore(t, Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
		if change.Op == Delete {
			return refusal
		}
		return nil
	}})
	parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
	setupCreate(t, s, "items", Record{"title": "a", "parent_id": parent})
	before := setupRowCounts(t, s)
	assert.ErrorIs(t, setupDelete(t, s, "parents", parent), refusal)
	assert.Equal(t, before, setupRowCounts(t, s))
}

func Test_Tx_Delete_Empty(t *testing.T) {
	var updates int
	s := setupTreeStore(t, Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
		if change.Op == Update {
			updates++
		}
		return nil
	}})
	parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
	item := setupCreatedID(t, s, "items", Record{"title": "a", "other_id": parent, "alt_id": parent})
	require.NoError(t, setupDelete(t, s, "parents", parent))
	stored := setupGet(t, s, "items", item)
	assert.Nil(t, stored["other_id"])
	assert.Nil(t, stored["alt_id"])
	assert.Equal(t, int64(2), stored["_version"])
	assert.Equal(t, 1, updates)
}

func Test_Tx_Delete_EmptyList(t *testing.T) {
	s := setupTreeStore(t)
	first := setupCreatedID(t, s, "items", Record{"title": "a"})
	middle := setupCreatedID(t, s, "items", Record{"title": "b"})
	last := setupCreatedID(t, s, "items", Record{"title": "c"})
	group := setupCreatedID(t, s, "groups", Record{"members": []string{first, middle, last}})
	require.NoError(t, setupDelete(t, s, "items", middle))
	stored := setupGet(t, s, "groups", group)
	assert.Equal(t, []string{first, last}, stored["members"])
	assert.Equal(t, int64(2), stored["_version"])
}
