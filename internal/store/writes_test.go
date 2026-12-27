package store

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const writeRules = `/* amer {"tables":{"parents":{"api":false},"items":{"api":false,"fields":{` +
	`"flag":{"type":"boolean"},"doc":{"type":"json"},"parent_id":{"type":"relation","table":"parents"},` +
	`"tags":{"type":"relations","table":"parents","on_delete":"empty"}}}}} */`

func setupWritesStore(tb testing.TB, hooks ...Hook) *Store {
	tb.Helper()
	opts := setupOptions(tb.TempDir(), setupSeries(setupTable("parents", "title TEXT"),
		setupTable("items", "title TEXT NOT NULL UNIQUE", "flag INTEGER", "doc TEXT", "raw BLOB",
			"parent_id TEXT REFERENCES parents(id)"), writeRules))
	opts.Hooks = hooks
	return setupStore(tb, opts)
}

func setupApplied(tb testing.TB, s *Store, writes ...Write) []Record {
	tb.Helper()
	records, err := s.Apply(context.Background(), rules.Who{Administrator: true}, writes)
	require.NoError(tb, err)
	return records
}

func assertSameJSON(t *testing.T, want, got any) {
	t.Helper()
	wanted, err := json.Marshal(want)
	require.NoError(t, err)
	given, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, string(wanted), string(given))
}

func Test_Store_Apply(t *testing.T) {
	s := setupWritesStore(t)
	parent, item := uuid.NewV7().String(), uuid.NewV7().String()

	records := setupApplied(t, s,
		Write{Op: Create, Table: "parents", Values: Record{"id": parent, "title": "p"}},
		Write{Op: Create, Table: "items", Values: Record{"id": item, "title": "a", "flag": true,
			"doc": map[string]any{"n": json.Number("9007199254740993")}, "parent_id": parent, "tags": []any{parent}}},
		Write{Op: Update, Table: "items", ID: item, Version: 1, Values: Record{"title": "b", "parent_id": nil, "tags": []any{}}},
		Write{Op: Delete, Table: "parents", ID: parent, Version: 1},
	)

	require.Len(t, records, 4)
	assert.Equal(t, parent, records[0]["id"])
	assert.Equal(t, "a", records[1]["title"])
	assert.Nil(t, records[3])
	read, err := s.Find(context.Background(), "items", item, rules.Who{Administrator: true}, nil)
	require.NoError(t, err)
	assertSameJSON(t, read.Item, records[2])
	assert.Equal(t, int64(2), records[2]["_version"])
	assert.NotContains(t, records[2], "raw")
	assert.JSONEq(t, `{"n":9007199254740993}`, string(records[2]["doc"].(json.RawMessage)))
	_, err = s.Find(context.Background(), "parents", parent, rules.Who{Administrator: true}, nil)
	assert.ErrorIs(t, err, ErrNotFound)
}

func Test_Store_Apply_refused(t *testing.T) {
	unknown := uuid.NewV7().String()
	cases := []struct {
		name         string
		write        Write
		onItem       bool
		wantErr      error
		wantProblems []schema.Problem
		wantConflict bool
		wantTable    string
	}{
		{name: "an unknown table", write: Write{Op: Create, Table: "nope"}, wantErr: ErrNoTable},
		{name: "an unknown table on an update", write: Write{Op: Update, Table: "nope", Version: 1}, wantErr: ErrNoTable},
		{name: "an unknown table on a delete", write: Write{Op: Delete, Table: "nope", Version: 1}, wantErr: ErrNoTable},
		{name: "an unknown record", write: Write{Op: Update, Table: "items", ID: unknown, Version: 1}, wantErr: ErrNotFound},
		{name: "an unknown record on a delete", write: Write{Op: Delete, Table: "items", ID: unknown, Version: 1}, wantErr: ErrNotFound},
		{name: "every problem at once", write: Write{Op: Create, Table: "items", Values: Record{"flag": "x", "nope": 1, "raw": "x", "_version": 3}},
			wantProblems: []schema.Problem{
				{Path: "_version", Code: schema.CodeReadOnly},
				{Path: "flag", Code: schema.CodeType, Params: map[string]any{"type": "boolean"}},
				{Path: "nope", Code: schema.CodeUnknown},
				{Path: "raw", Code: schema.CodeUnknown},
				{Path: "title", Code: schema.CodeRequired},
			}},
		{name: "a value another record has", write: Write{Op: Create, Table: "items", Values: Record{"title": "a"}},
			wantProblems: []schema.Problem{{Path: "title", Code: schema.CodeUnique}}},
		{name: "an empty id", write: Write{Op: Create, Table: "items", Values: Record{"id": "", "title": "z"}},
			wantProblems: []schema.Problem{{Path: "id", Code: schema.CodeType, Params: map[string]any{"type": "id"}}}},
		{name: "an id is never changed", onItem: true, write: Write{Op: Update, Table: "items", Version: 1, Values: Record{"id": unknown}},
			wantProblems: []schema.Problem{{Path: "id", Code: schema.CodeReadOnly}}},
		{name: "a relation to nothing", onItem: true, write: Write{Op: Update, Table: "items", Version: 1, Values: Record{"parent_id": unknown}},
			wantProblems: []schema.Problem{{Path: "parent_id", Code: schema.CodeUnknownRecord, Params: map[string]any{"table": "parents"}}}},
		{name: "a version passed", onItem: true, write: Write{Op: Update, Table: "items", Version: 2, Values: Record{"title": "z"}}, wantConflict: true},
		{name: "a version passed on a delete", onItem: true, write: Write{Op: Delete, Table: "items", Version: 2}, wantConflict: true},
		{name: "no version", onItem: true, write: Write{Op: Update, Table: "items", Values: Record{"title": "z"}}},
		{name: "no version on a delete", onItem: true, write: Write{Op: Delete, Table: "items"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupWritesStore(t)
			item := setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "a"}})[0]
			if c.onItem {
				c.write.ID = item["id"].(string)
			}

			records, err := s.Apply(context.Background(), rules.Who{Administrator: true}, []Write{{Op: Create, Table: "items", Values: Record{"title": "first"}}, c.write})

			assert.Nil(t, records)
			var failed *WriteError
			require.ErrorAs(t, err, &failed)
			assert.Equal(t, 1, failed.Index)
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
			}
			var invalid *InvalidError
			assert.Equal(t, c.wantProblems != nil, errors.As(err, &invalid))
			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, invalid.Problems)
			}
			var conflict *ConflictError
			require.Equal(t, c.wantConflict, errors.As(err, &conflict))
			if c.wantConflict {
				assertSameJSON(t, item, conflict.Current)
			}
			page, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, nil)
			require.NoError(t, err)
			assert.Equal(t, "a", setupTitles(page.Items))
		})
	}
}

func Test_Store_Apply_hooks(t *testing.T) {
	var after atomic.Int32
	var parent string
	s := setupWritesStore(t, Hook{Table: "items",
		Before: func(tx *Tx, change *Change) error {
			switch change.After["title"] {
			case "locked":
				return &Refusal{Code: "locked"}
			case "elsewhere":
				_, err := tx.Update("parents", parent, 5, Record{"title": "z"})
				return err
			}
			change.After["raw"] = []byte{1}
			return nil
		},
		After: func(context.Context, Change) error { after.Add(1); return nil },
	})
	parent = setupApplied(t, s, Write{Op: Create, Table: "parents", Values: Record{"title": "p"}})[0]["id"].(string)
	cases := []struct {
		name         string
		title        string
		wantRefusal  bool
		wantConflict bool
	}{
		{name: "a hook may set a column that is not served, never shown", title: "a"},
		{name: "a hook refuses the whole batch", title: "locked", wantRefusal: true},
		{name: "a conflict met on another table shows that record", title: "elsewhere", wantConflict: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			after.Store(0)

			records, err := s.Apply(context.Background(), rules.Who{Administrator: true}, []Write{
				{Op: Create, Table: "items", Values: Record{"title": "first " + c.title}},
				{Op: Create, Table: "items", Values: Record{"title": c.title}},
			})

			var refusal *Refusal
			assert.Equal(t, c.wantRefusal, errors.As(err, &refusal))
			var conflict *ConflictError
			require.Equal(t, c.wantConflict, errors.As(err, &conflict))
			if c.wantConflict {
				assert.Equal(t, parent, conflict.Current["id"])
				assert.Equal(t, "p", conflict.Current["title"])
			}
			if c.wantRefusal || c.wantConflict {
				assert.Nil(t, records)
				assert.Zero(t, after.Load())
				return
			}
			require.NoError(t, err)
			assert.NotContains(t, records[1], "raw")
			assert.Equal(t, int32(2), after.Load())
		})
	}
}

func Test_Store_Apply_concurrent(t *testing.T) {
	const clients = 20
	s := setupWritesStore(t)
	id := setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "a"}})[0]["id"].(string)
	var won, lost atomic.Int32
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			_, err := s.Apply(context.Background(), rules.Who{Administrator: true}, []Write{
				{Op: Update, Table: "items", ID: id, Version: 1, Values: Record{"flag": i%2 == 0}},
				{Op: Create, Table: "parents", Values: Record{"title": "p"}},
			})
			var conflict *ConflictError
			switch {
			case err == nil:
				won.Add(1)
			case errors.As(err, &conflict):
				lost.Add(1)
			}
		})
	}
	wg.Wait()

	assert.Equal(t, int32(1), won.Load())
	assert.Equal(t, int32(clients-1), lost.Load())
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM parents"))
}
