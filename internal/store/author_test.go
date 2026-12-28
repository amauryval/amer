package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
)

var errResolver = errors.New("the provider cannot be asked")

func setupAuthor(who rules.Who, err error) context.Context {
	return rules.WithResolver(context.Background(), func() (rules.Who, error) { return who, err })
}

func authorName(who *rules.Who) string {
	if who == nil {
		return "nil"
	}
	return "id:" + who.ID
}

func setupAuthored(t *testing.T, seen *[]string) *Store {
	t.Helper()
	var s *Store
	record := func(phase string, c Change) {
		*seen = append(*seen, fmt.Sprintf("%s %s %v %s", phase, c.Table, c.Op, authorName(c.Author)))
	}
	s = setupTreeStore(t,
		Hook{Table: "parents",
			Before: func(tx *Tx, c *Change) error {
				record("before", *c)
				if c.After["title"] == "nested" {
					_, err := tx.Create("items", Record{"title": "a"})
					return err
				}
				return nil
			},
			After: func(ctx context.Context, c Change) error {
				record("after", c)
				if c.After["title"] == "from after" {
					return s.Write(ctx, func(tx *Tx) error {
						_, err := tx.Create("items", Record{"title": "a"})
						return err
					})
				}
				return nil
			},
		},
		Hook{Table: "items",
			Before: func(_ *Tx, c *Change) error {
				record("before", *c)
				return nil
			},
			After: func(_ context.Context, c Change) error {
				record("after", c)
				return nil
			},
		},
	)
	return s
}

func setupParentRow(tb testing.TB, s *Store) string {
	tb.Helper()
	return setupCreatedID(tb, s, "parents", Record{"title": "a"})
}

func setupParentWithItem(column string) func(testing.TB, *Store) string {
	return func(tb testing.TB, s *Store) string {
		parent := setupParentRow(tb, s)
		setupCreatedID(tb, s, "items", Record{"title": "a", column: parent})
		return parent
	}
}

func Test_Hooks_AuthorOfWrites(t *testing.T) {
	ctx := setupAuthor(rules.Who{ID: "user-1"}, nil)
	cases := []struct {
		name     string
		prepare  func(testing.TB, *Store) string
		write    func(tx *Tx, id string) error
		wantSeen []string
	}{
		{
			name: "create",
			write: func(tx *Tx, _ string) error {
				_, err := tx.Create("parents", Record{"title": "a"})
				return err
			},
			wantSeen: []string{"before parents create id:user-1", "after parents create id:user-1"},
		},
		{
			name:    "update",
			prepare: setupParentRow,
			write: func(tx *Tx, id string) error {
				_, err := tx.Update("parents", id, 0, Record{"title": "b"})
				return err
			},
			wantSeen: []string{"before parents update id:user-1", "after parents update id:user-1"},
		},
		{
			name:    "delete",
			prepare: setupParentRow,
			write: func(tx *Tx, id string) error {
				return tx.Delete("parents", id, 0)
			},
			wantSeen: []string{"before parents delete id:user-1", "after parents delete id:user-1"},
		},
		{
			name:    "cascade delete",
			prepare: setupParentWithItem("parent_id"),
			write: func(tx *Tx, id string) error {
				return tx.Delete("parents", id, 0)
			},
			wantSeen: []string{
				"before parents delete id:user-1", "after parents delete id:user-1",
				"before items delete id:user-1", "after items delete id:user-1",
			},
		},
		{
			name:    "withdrawal of an on_delete empty",
			prepare: setupParentWithItem("other_id"),
			write: func(tx *Tx, id string) error {
				return tx.Delete("parents", id, 0)
			},
			wantSeen: []string{
				"before parents delete id:user-1", "after parents delete id:user-1",
				"before items update id:user-1", "after items update id:user-1",
			},
		},
		{
			name: "write nested in a before hook",
			write: func(tx *Tx, _ string) error {
				_, err := tx.Create("parents", Record{"title": "nested"})
				return err
			},
			wantSeen: []string{
				"before parents create id:user-1", "after parents create id:user-1",
				"before items create id:user-1", "after items create id:user-1",
			},
		},
		{
			name: "write made by an after hook with its context",
			write: func(tx *Tx, _ string) error {
				_, err := tx.Create("parents", Record{"title": "from after"})
				return err
			},
			wantSeen: []string{
				"before parents create id:user-1", "after parents create id:user-1",
				"before items create id:user-1", "after items create id:user-1",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var seen []string
			s := setupAuthored(t, &seen)
			id := ""
			if c.prepare != nil {
				id = c.prepare(t, s)
			}
			seen = nil

			require.NoError(t, s.Write(ctx, func(tx *Tx) error { return c.write(tx, id) }))

			assert.ElementsMatch(t, c.wantSeen, seen)
		})
	}
}

func Test_Hooks_AuthorWithoutResolver(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{name: "no resolver is a nil author", ctx: context.Background(), want: "nil"},
		{name: "visitor is a non-nil author without identifier", ctx: setupAuthor(rules.Who{}, nil), want: "id:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var seen []string
			s := setupAuthored(t, &seen)

			require.NoError(t, s.Write(c.ctx, func(tx *Tx) error {
				_, err := tx.Create("parents", Record{"title": "a"})
				return err
			}))

			assert.Equal(t, []string{"before parents create " + c.want, "after parents create " + c.want}, seen)
		})
	}
}

func Test_Hooks_AuthorIsolated(t *testing.T) {
	var seen []string
	s := setupTreeStore(t,
		Hook{Table: "parents", Before: func(_ *Tx, c *Change) error {
			c.Author.ID = "changed"
			c.Author.Roles[0] = "changed"
			return nil
		}},
		Hook{Table: "parents",
			Before: func(_ *Tx, c *Change) error {
				seen = append(seen, "before "+c.Author.ID+" "+c.Author.Roles[0])
				return nil
			},
			After: func(_ context.Context, c Change) error {
				seen = append(seen, "after "+c.Author.ID+" "+c.Author.Roles[0])
				return nil
			},
		},
	)

	require.NoError(t, s.Write(setupAuthor(rules.Who{ID: "user-1", Roles: []string{"editor"}}, nil), func(tx *Tx) error {
		_, err := tx.Create("parents", Record{"title": "a"})
		return err
	}))

	assert.Equal(t, []string{"before user-1 editor", "after user-1 editor"}, seen)
}

func Test_Hooks_AuthorFailing(t *testing.T) {
	ctx := setupAuthor(rules.Who{}, errResolver)
	cases := []struct {
		name  string
		table string
		write func(tx *Tx, id string) error
	}{
		{name: "create with a before hook", table: "parents", write: func(tx *Tx, _ string) error {
			_, err := tx.Create("parents", Record{"title": "b"})
			return err
		}},
		{name: "update with a before hook", table: "parents", write: func(tx *Tx, id string) error {
			_, err := tx.Update("parents", id, 0, Record{"title": "b"})
			return err
		}},
		{name: "delete with a before hook", table: "parents", write: func(tx *Tx, id string) error {
			return tx.Delete("parents", id, 0)
		}},
		{name: "create with an after hook only", table: "items", write: func(tx *Tx, _ string) error {
			_, err := tx.Create("items", Record{"title": "b"})
			return err
		}},
		{name: "update with an after hook only", table: "items", write: func(tx *Tx, id string) error {
			_, err := tx.Update("items", id, 0, Record{"title": "b"})
			return err
		}},
		{name: "delete with an after hook only", table: "items", write: func(tx *Tx, id string) error {
			return tx.Delete("items", id, 0)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupTreeStore(t,
				Hook{Table: "parents", Before: func(*Tx, *Change) error { return nil }},
				Hook{Table: "items", After: func(context.Context, Change) error { return nil }},
			)
			id := setupCreatedID(t, s, c.table, Record{"title": "a"})

			err := s.Write(ctx, func(tx *Tx) error { return c.write(tx, id) })

			assert.ErrorIs(t, err, errResolver)
			assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM "+c.table))
			assert.Equal(t, "a", setupGet(t, s, c.table, id)["title"])
		})
	}
}

func Test_Hooks_AuthorFailingOtherTable(t *testing.T) {
	s := setupTreeStore(t, Hook{Table: "parents", Before: func(*Tx, *Change) error { return nil }})

	require.NoError(t, s.Write(setupAuthor(rules.Who{}, errResolver), func(tx *Tx) error {
		_, err := tx.Create("groups", Record{"title": "a"})
		return err
	}))

	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM groups"))
}

func Test_Hooks_AuthorWithoutHooks(t *testing.T) {
	calls := 0
	s := setupTreeStore(t)
	ctx := rules.WithResolver(context.Background(), func() (rules.Who, error) {
		calls++
		return rules.Who{}, nil
	})

	require.NoError(t, s.Write(ctx, func(tx *Tx) error {
		_, err := tx.Create("parents", Record{"title": "a"})
		return err
	}))

	assert.Zero(t, calls)
}

func Test_Hooks_AuthorBlocking(t *testing.T) {
	s := setupTreeStore(t, Hook{Table: "items", Before: func(*Tx, *Change) error { return nil }})
	release := make(chan struct{})
	blocked := rules.WithResolver(context.Background(), func() (rules.Who, error) {
		<-release
		return rules.Who{}, nil
	})
	done := make(chan error, 1)
	go func() {
		done <- s.Write(blocked, func(tx *Tx) error {
			_, err := tx.Create("items", Record{"title": "a"})
			return err
		})
	}()
	other := make(chan error, 1)
	go func() {
		other <- s.Write(context.Background(), func(tx *Tx) error {
			_, err := tx.Create("items", Record{"title": "b"})
			return err
		})
	}()

	select {
	case err := <-other:
		close(release)
		require.NoError(t, err)
		require.NoError(t, <-done)
	case <-time.After(10 * time.Second):
		close(release)
		require.FailNow(t, "a write waited for the resolver of another write")
	}
}
