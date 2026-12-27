package store

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const accessRules = `/* amer {"tables":{` +
	`"parents":{"api":true,"fields":{"title":{"type":"text"}},"roles":{"editor":"write"}},` +
	`"items":{"api":true,"fields":{"title":{"type":"text"},` +
	`"parent_id":{"type":"relation","table":"parents","on_delete":"empty"},` +
	`"origin_id":{"type":"relation","table":"items","on_delete":"empty"},` +
	`"tags":{"type":"relations","table":"parents","on_delete":"empty"}},` +
	`"roles":{"editor":"write","viewer":"read","writer":"write"},"public":{"fields":["title"]}},` +
	`"reports":{"api":true,"fields":{"title":{"type":"text"}},"roles":{"editor":"read"}},` +
	`"notes":{"api":false,"fields":{"item_id":{"type":"relation","table":"items","on_delete":"cascade"}}}}} */`

var (
	editor = rules.Who{Roles: []string{"editor"}}
	viewer = rules.Who{Roles: []string{"viewer"}}
	writer = rules.Who{Roles: []string{"writer"}}
)

func setupAccessStore(tb testing.TB, hooks ...Hook) *Store {
	tb.Helper()
	opts := setupOptions(tb.TempDir(), setupSeries(setupTable("parents", "title TEXT"),
		setupTable("items", "title TEXT", "parent_id TEXT REFERENCES parents(id)", "origin_id TEXT REFERENCES items(id)"),
		setupTable("reports", "title TEXT"), setupTable("notes", "item_id TEXT REFERENCES items(id)"), accessRules))
	opts.Hooks = hooks
	return setupStore(tb, opts)
}

func setupAccess(t *testing.T) (*Store, string, string) {
	t.Helper()
	s := setupAccessStore(t)
	parent := setupApplied(t, s, Write{Op: Create, Table: "parents", Values: Record{"title": "p"}})[0]["id"].(string)
	item := setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "a"}})[0]["id"].(string)
	return s, parent, item
}

func Test_Store_Apply_rights(t *testing.T) {
	cases := []struct {
		name    string
		by      rules.Who
		write   Write
		wantErr error
	}{
		{name: "a table absent for the user", by: writer, write: Write{Op: Create, Table: "parents", Values: Record{"title": "z"}}, wantErr: ErrNoTable},
		{name: "an unknown table", by: editor, write: Write{Op: Create, Table: "nope"}, wantErr: ErrNoTable},
		{name: "a table the api does not serve", by: editor, write: Write{Op: Create, Table: "notes"}, wantErr: ErrNoTable},
		{name: "a table only read", by: editor, write: Write{Op: Create, Table: "reports", Values: Record{"title": "z"}}, wantErr: ErrForbidden},
		{name: "a table only read by a viewer", by: viewer, write: Write{Op: Create, Table: "items", Values: Record{"title": "z"}}, wantErr: ErrForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _, _ := setupAccess(t)

			records, err := s.Apply(context.Background(), c.by, []Write{c.write})

			assert.Nil(t, records)
			var failed *WriteError
			require.ErrorAs(t, err, &failed)
			assert.Equal(t, 0, failed.Index)
			assert.ErrorIs(t, err, c.wantErr)
		})
	}
}

func Test_Store_Apply_written(t *testing.T) {
	cases := []struct {
		name  string
		by    rules.Who
		write Write
	}{
		{name: "a table the user writes", by: editor, write: Write{Op: Create, Table: "parents", Values: Record{"title": "z"}}},
		{name: "a table written by a role of its own", by: writer, write: Write{Op: Create, Table: "items", Values: Record{"title": "z"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _, _ := setupAccess(t)

			records, err := s.Apply(context.Background(), c.by, []Write{c.write})

			require.NoError(t, err)
			require.Len(t, records, 1)
			assert.Equal(t, "z", records[0]["title"])
		})
	}
}

func Test_Store_Apply_batchRefused(t *testing.T) {
	s, _, _ := setupAccess(t)
	writes := []Write{
		{Op: Create, Table: "parents", Values: Record{"title": "z"}},
		{Op: Create, Table: "reports", Values: Record{"title": "z"}},
	}

	records, err := s.Apply(context.Background(), editor, writes)

	assert.Nil(t, records)
	var failed *WriteError
	require.ErrorAs(t, err, &failed)
	assert.Equal(t, 1, failed.Index)
	assert.ErrorIs(t, err, ErrForbidden)
	assert.Equal(t, 1, setupCount(t, s, "SELECT COUNT(*) FROM parents"))
}

func applyProblems(t *testing.T, s *Store, by rules.Who, item string, values Record) []schema.Problem {
	t.Helper()
	_, err := s.Apply(context.Background(), by, []Write{{Op: Update, Table: "items", ID: item, Version: 1, Values: values}})
	var invalid *InvalidError
	require.ErrorAs(t, err, &invalid)
	return invalid.Problems
}

func Test_Store_Apply_hiddenTargets(t *testing.T) {
	cases := []struct {
		name   string
		values func(id string) Record
	}{
		{name: "a relation", values: func(id string) Record { return Record{"parent_id": id} }},
		{name: "a list", values: func(id string) Record { return Record{"tags": []any{id}} }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, parent, item := setupAccess(t)

			hidden := applyProblems(t, s, writer, item, c.values(parent))
			missing := applyProblems(t, s, writer, item, c.values(uuid.NewV7().String()))

			require.NotEmpty(t, hidden)
			assert.Equal(t, schema.CodeUnknownRecord, hidden[0].Code)
			assert.Equal(t, missing, hidden)
		})
	}
}

func Test_Store_Apply_readTarget(t *testing.T) {
	s, parent, item := setupAccess(t)

	records, err := s.Apply(context.Background(), editor, []Write{{Op: Update, Table: "items", ID: item, Version: 1,
		Values: Record{"parent_id": parent, "tags": []any{parent}}}})

	require.NoError(t, err)
	require.Len(t, records, 1)
}

func Test_Store_Apply_pointedBack(t *testing.T) {
	cases := []struct {
		name    string
		pointed []any
		sent    []any
		refused bool
	}{
		{name: "sent back alone", pointed: []any{"p"}, sent: []any{"p"}},
		{name: "sent back in a longer list", pointed: []any{"p", "q"}, sent: []any{"p", "q"}},
		{name: "adding another hidden one is refused", pointed: []any{"p"}, sent: []any{"p", "q"}, refused: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, parent, item := setupAccess(t)
			other := setupApplied(t, s, Write{Op: Create, Table: "parents", Values: Record{"title": "q"}})[0]["id"].(string)
			pointed, sent := replaceIDs(c.pointed, parent, other), replaceIDs(c.sent, parent, other)
			setupApplied(t, s, Write{Op: Update, Table: "items", ID: item, Version: 1, Values: Record{"tags": pointed}})

			_, err := s.Apply(context.Background(), writer, []Write{{Op: Update, Table: "items", ID: item, Version: 2,
				Values: Record{"title": "b", "tags": sent}}})

			if c.refused {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				return
			}
			require.NoError(t, err)
		})
	}
}

func replaceIDs(names []any, parent, other string) []any {
	ids := make([]any, len(names))
	for i, name := range names {
		ids[i] = map[string]string{"p": parent, "q": other}[name.(string)]
	}
	return ids
}

func Test_Store_Apply_ownRecord(t *testing.T) {
	cases := []struct {
		name   string
		writes func(id string) []Write
	}{
		{name: "itself", writes: func(id string) []Write {
			return []Write{{Op: Create, Table: "items", Values: Record{"id": id, "origin_id": id}}}
		}},
		{name: "one created earlier in the batch", writes: func(id string) []Write {
			return []Write{
				{Op: Create, Table: "items", Values: Record{"id": id}},
				{Op: Create, Table: "items", Values: Record{"origin_id": id}},
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _, _ := setupAccess(t)
			writes := c.writes(uuid.NewV7().String())

			records, err := s.Apply(context.Background(), writer, writes)

			require.NoError(t, err)
			assert.Len(t, records, len(writes))
		})
	}
}

func Test_Store_Apply_cascadeUnrestricted(t *testing.T) {
	s, _, item := setupAccess(t)
	setupApplied(t, s, Write{Op: Create, Table: "notes", Values: Record{"item_id": item}})

	_, err := s.Apply(context.Background(), writer, []Write{{Op: Delete, Table: "items", ID: item, Version: 1}})

	require.NoError(t, err)
	assert.Equal(t, 0, setupCount(t, s, "SELECT COUNT(*) FROM notes"))
}

func Test_Store_Apply_hookUnrestricted(t *testing.T) {
	var parent string
	s := setupAccessStore(t, Hook{Table: "items", Before: func(tx *Tx, change *Change) error {
		if change.After["title"] != "hook" {
			return nil
		}
		_, err := tx.Update("parents", parent, 1, Record{"title": "hooked"})
		return err
	}})
	parent = setupApplied(t, s, Write{Op: Create, Table: "parents", Values: Record{"title": "p"}})[0]["id"].(string)

	_, err := s.Apply(context.Background(), writer, []Write{{Op: Create, Table: "items", Values: Record{"title": "hook"}}})

	require.NoError(t, err)
	assert.Equal(t, "hooked", setupGet(t, s, "parents", parent)["title"])
}

func Test_Store_Apply_hookConflict(t *testing.T) {
	cases := []struct {
		name     string
		by       rules.Who
		wantCurr bool
	}{
		{name: "a conflict on a table the user cannot read has no record", by: writer},
		{name: "a conflict on a table the administrator reads has its record", by: admin, wantCurr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var parent string
			s := setupAccessStore(t, Hook{Table: "items", Before: func(tx *Tx, change *Change) error {
				if change.After["title"] != "stale" {
					return nil
				}
				_, err := tx.Update("parents", parent, 5, Record{"title": "z"})
				return err
			}})
			parent = setupApplied(t, s, Write{Op: Create, Table: "parents", Values: Record{"title": "p"}})[0]["id"].(string)

			_, err := s.Apply(context.Background(), c.by, []Write{{Op: Create, Table: "items", Values: Record{"title": "stale"}}})

			var conflict *ConflictError
			require.ErrorAs(t, err, &conflict)
			if c.wantCurr {
				assert.NotNil(t, conflict.Current)
				return
			}
			assert.Nil(t, conflict.Current)
		})
	}
}
