package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// beforeSpy is a BeforeFiles that counts its calls and the undos, and keeps the snapshot it is given.
type beforeSpy struct {
	path   string
	err    error
	calls  int
	undone int
}

func (s *beforeSpy) hook(ctx context.Context, snapshot func(context.Context, string) error) (func() error, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	if err := snapshot(ctx, s.path); err != nil {
		return nil, err
	}
	return func() error {
		s.undone++
		return nil
	}, nil
}

func Test_Store_BeforeFiles(t *testing.T) {
	tableA := setupTable("parts_parents", "title TEXT")
	tableB := setupTable("parts_items", "title TEXT")
	first := setupComponent("parts", tableA)
	second := setupComponent("parts", tableA, tableB)
	broken := setupComponent("parts", tableA, "CREATE TABLE parts_broken (")
	boom := errors.New("the archive cannot be made")
	cases := []struct {
		name        string
		existing    bool
		series      Series
		hookErr     error
		nilHook     bool
		fails       bool
		wantCalls   int
		wantUndone  int
		wantVersion int
	}{
		{name: "a new database", series: second, wantVersion: 2},
		{name: "no file pending", existing: true, series: first, wantVersion: 1},
		{name: "files pending on an existing database", existing: true, series: second, wantCalls: 1, wantVersion: 2},
		{name: "a file failing is undone", existing: true, series: broken, fails: true, wantCalls: 1, wantUndone: 1, wantVersion: 1},
		{name: "a hook refusing refuses the start", existing: true, series: second, hookErr: boom, fails: true, wantCalls: 1, wantVersion: 1},
		{name: "no hook", existing: true, series: second, nilHook: true, wantVersion: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.existing {
				s, err := Open(t.Context(), setupOptions(dir, first))
				require.NoError(t, err)
				require.NoError(t, s.Close())
			}
			spy := &beforeSpy{path: filepath.Join(t.TempDir(), DatabaseFile), err: c.hookErr}
			opts := setupOptions(dir, c.series)
			if !c.nilHook {
				opts.BeforeFiles = spy.hook
			}

			s, err := Open(t.Context(), opts)
			if s != nil {
				t.Cleanup(func() { assert.NoError(t, s.Close()) })
			}

			if c.fails {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			if c.hookErr != nil {
				assert.ErrorIs(t, err, c.hookErr)
			}
			assert.Equal(t, c.wantCalls, spy.calls)
			assert.Equal(t, c.wantUndone, spy.undone)
			found, err := Inspect(t.Context(), filepath.Join(dir, DatabaseFile), nil)
			require.NoError(t, err)
			assert.Equal(t, c.wantVersion, found.SchemaVersion)
			if spy.calls == 1 && c.hookErr == nil {
				copied, err := Inspect(t.Context(), spy.path, nil)
				require.NoError(t, err)
				assert.Equal(t, 1, copied.SchemaVersion)
				usable, err := Open(t.Context(), setupOptions(filepath.Dir(spy.path), first))
				require.NoError(t, err)
				assert.NoError(t, usable.Close())
			}
		})
	}
}
