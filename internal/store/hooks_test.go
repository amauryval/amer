package store

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupHooked(t *testing.T, hooks ...Hook) *Store {
	t.Helper()
	opts := setupOptions(t.TempDir(), setupItemsSeries())
	opts.Hooks = hooks
	return setupStore(t, opts)
}

func Test_Hooks_UnknownTable(t *testing.T) {
	opts := setupOptions(t.TempDir(), setupItemsSeries())
	opts.Hooks = []Hook{{Table: "missing"}}
	_, err := Open(context.Background(), opts)
	assert.ErrorIs(t, err, ErrUnknownTable)
}

func Test_Hooks_Order(t *testing.T) {
	var order []string
	s := setupHooked(t,
		Hook{Table: "items", Before: func(*Tx, *Change) error { order = append(order, "before 1"); return nil }},
		Hook{Table: "items", Before: func(*Tx, *Change) error { order = append(order, "before 2"); return nil }},
		Hook{Table: "items", After: func(context.Context, Change) error { order = append(order, "after 1"); return nil }},
		Hook{Table: "items", After: func(context.Context, Change) error { order = append(order, "after 2"); return nil }},
	)
	setupCreate(t, s, "items", Record{"title": "a"})
	assert.Equal(t, []string{"before 1", "before 2", "after 1", "after 2"}, order)
}

func Test_Hooks_Change(t *testing.T) {
	var seen []Change
	s := setupHooked(t, Hook{Table: "items", After: func(_ context.Context, c Change) error {
		seen = append(seen, c)
		return nil
	}})
	id := setupCreate(t, s, "items", Record{"title": "a"})["id"].(string)
	setupWrite(t, s, func(tx *Tx) error {
		_, err := tx.Update("items", id, 0, Record{"title": "b"})
		return err
	})
	setupWrite(t, s, func(tx *Tx) error { return tx.Delete("items", id, 0) })

	require.Len(t, seen, 3)
	assert.Equal(t, Create, seen[0].Op)
	assert.Nil(t, seen[0].Before)
	assert.NotNil(t, seen[0].After)
	assert.Equal(t, Update, seen[1].Op)
	assert.NotNil(t, seen[1].Before)
	assert.NotNil(t, seen[1].After)
	assert.Equal(t, Delete, seen[2].Op)
	assert.NotNil(t, seen[2].Before)
	assert.Nil(t, seen[2].After)
}

func Test_Hooks_Completion(t *testing.T) {
	s := setupHooked(t, Hook{Table: "items", Before: func(_ *Tx, c *Change) error {
		c.After["body"] = "filled"
		return nil
	}})
	created := setupCreate(t, s, "items", Record{"title": "a"})
	assert.Equal(t, "filled", created["body"])

	var updated Record
	setupWrite(t, s, func(tx *Tx) error {
		var err error
		updated, err = tx.Update("items", created["id"].(string), 0, Record{"title": "b"})
		return err
	})
	assert.Equal(t, "b", updated["title"])
	assert.Equal(t, "filled", updated["body"])
}

func Test_Hooks_SystemColumns(t *testing.T) {
	cases := []struct {
		name   string
		column string
		value  any
	}{
		{name: "id", column: "id", value: testAbsent},
		{name: "_version", column: "_version", value: int64(9)},
		{name: "created_at", column: "created_at", value: "2000-01-01T00:00:00.000Z"},
		{name: "updated_at", column: "updated_at", value: "2000-01-01T00:00:00.000Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupHooked(t, Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
				change.After[c.column] = c.value
				return nil
			}})
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create("items", Record{"title": "a"})
				return err
			})
			assert.ErrorContains(t, err, "is set by the engine")
			assert.Zero(t, setupCount(t, s, "SELECT count(*) FROM items"))
		})
	}
}

func Test_Hooks_SystemColumnsOnUpdate(t *testing.T) {
	s := setupHooked(t, Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
		if change.Op == Update {
			change.After["_version"] = int64(9)
		}
		return nil
	}})
	id := setupCreate(t, s, "items", Record{"title": "a"})["id"].(string)
	err := s.Write(context.Background(), func(tx *Tx) error {
		_, err := tx.Update("items", id, 0, Record{"title": "b"})
		return err
	})
	assert.ErrorContains(t, err, "is set by the engine")
	assert.Equal(t, int64(1), setupGet(t, s, "items", id)["_version"])
}

func Test_Hooks_Refusal(t *testing.T) {
	cases := []struct {
		name   string
		ignore bool
	}{
		{name: "returned by the write function"},
		{name: "ignored by the write function", ignore: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupHooked(t, Hook{Table: "items", Before: func(tx *Tx, _ *Change) error {
				if _, err := tx.Create("parents", Record{"title": "side"}); err != nil {
					return err
				}
				return &Refusal{Code: "title_taken", Params: map[string]any{"title": "a"}}
			}})
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create("items", Record{"title": "a"})
				if c.ignore {
					return nil
				}
				return err
			})
			if c.ignore {
				require.NoError(t, err)
			} else {
				var refusal *Refusal
				require.ErrorAs(t, err, &refusal)
				assert.Equal(t, "title_taken", refusal.Code)
				assert.Equal(t, map[string]any{"title": "a"}, refusal.Params)
			}
			assert.Zero(t, setupCount(t, s, "SELECT count(*) FROM items"))
			assert.Zero(t, setupCount(t, s, "SELECT count(*) FROM parents"))
		})
	}
}

func Test_Hooks_SideWrites(t *testing.T) {
	var ops []Op
	s := setupHooked(t,
		Hook{Table: "items", Before: func(tx *Tx, _ *Change) error {
			_, err := tx.Create("parents", Record{"title": "from items"})
			return err
		}},
		Hook{Table: "parents", After: func(_ context.Context, c Change) error {
			ops = append(ops, c.Op)
			return nil
		}},
	)
	setupCreate(t, s, "items", Record{"title": "a"})
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM parents"))
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM items"))
	assert.Equal(t, []Op{Create}, ops)
}

func Test_Hooks_TooDeep(t *testing.T) {
	s := setupHooked(t, Hook{Table: "items", Before: func(tx *Tx, _ *Change) error {
		_, err := tx.Create("items", Record{"title": "deeper"})
		return err
	}})
	err := s.Write(context.Background(), func(tx *Tx) error {
		_, err := tx.Create("items", Record{"title": "a"})
		return err
	})
	assert.ErrorContains(t, err, "levels deep")
	setupCreate(t, s, "parents", Record{"title": "still works"})
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM parents"))
}

func Test_Hooks_After(t *testing.T) {
	var seen []string
	s := setupHooked(t,
		Hook{Table: "items", After: func(_ context.Context, c Change) error {
			seen = append(seen, "1:"+c.After["title"].(string))
			return errors.New("ignored")
		}},
		Hook{Table: "items", After: func(context.Context, Change) error { panic("ignored") }},
		Hook{Table: "items", After: func(_ context.Context, c Change) error {
			seen = append(seen, "3:"+c.After["title"].(string))
			return nil
		}},
	)
	setupWrite(t, s, func(tx *Tx) error {
		if _, err := tx.Create("items", Record{"title": "a"}); err != nil {
			return err
		}
		_, err := tx.Create("items", Record{"title": "b"})
		return err
	})
	assert.Equal(t, []string{"1:a", "3:a", "1:b", "3:b"}, seen)

	err := s.Write(context.Background(), func(tx *Tx) error {
		if _, err := tx.Create("items", Record{"title": "c"}); err != nil {
			return err
		}
		return errors.New("stop")
	})
	require.Error(t, err)
	assert.Equal(t, []string{"1:a", "3:a", "1:b", "3:b"}, seen)
}
