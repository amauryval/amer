package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_Snapshot(t *testing.T) {
	cases := []struct {
		name        string
		existing    bool
		closed      bool
		wantFailure bool
		wantErr     error
	}{
		{name: "a path not yet taken"},
		{name: "a path already taken", existing: true, wantFailure: true},
		{name: "a closed store", closed: true, wantErr: ErrClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
			setupCreate(t, s, "items", Record{"title": "a"})
			target := filepath.Join(t.TempDir(), DatabaseFile)
			if c.existing {
				require.NoError(t, os.WriteFile(target, []byte("taken"), 0o600))
			}
			if c.closed {
				require.NoError(t, s.Close())
			}

			err := s.Snapshot(t.Context(), target)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			if c.wantFailure {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			copied := setupStore(t, setupOptions(filepath.Dir(target), setupItemsSeries()))
			assert.Equal(t, 1, setupCount(t, copied, "SELECT count(*) FROM items"))
		})
	}
}

func Test_Store_Snapshot_underWrites(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	var writes sync.WaitGroup
	writes.Add(1)
	go func() {
		defer writes.Done()
		for range 200 {
			err := s.Write(t.Context(), func(tx *Tx) error {
				_, err := tx.Create("items", Record{"title": "b"})
				return err
			})
			assert.NoError(t, err)
		}
	}()
	target := filepath.Join(t.TempDir(), DatabaseFile)

	require.NoError(t, s.Snapshot(t.Context(), target))

	writes.Wait()
	copied := setupStore(t, setupOptions(filepath.Dir(target), setupItemsSeries()))
	require.NoError(t, copied.Verify(t.Context()))
}

func Test_Store_Verify(t *testing.T) {
	cases := []struct {
		name    string
		broken  bool
		wantErr bool
	}{
		{name: "a sound database"},
		{name: "a broken foreign key", broken: true, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupOptions(dir, setupItemsSeries()))
			if c.broken {
				require.NoError(t, s.Close())
				breakForeignKey(t, dir)
				s = setupStore(t, setupOptions(dir, setupItemsSeries()))
			}

			err := s.Verify(t.Context())

			if c.wantErr {
				assert.ErrorContains(t, err, "foreign keys broken")
				return
			}
			assert.NoError(t, err)
		})
	}
}

func breakForeignKey(tb testing.TB, dir string) {
	tb.Helper()
	db, err := sql.Open("sqlite", filepath.Join(dir, DatabaseFile))
	require.NoError(tb, err)
	defer func() { assert.NoError(tb, db.Close()) }()
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA foreign_keys = OFF")
	require.NoError(tb, err)
	_, err = db.Exec("INSERT INTO items (id, created_at, updated_at, _version, title, parent_id) " +
		"VALUES ('i1', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 1, 'a', 'missing')")
	require.NoError(tb, err)
}
