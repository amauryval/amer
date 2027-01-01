package amer

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type sweepSetup struct {
	storage  *store.Store
	contents *files.Dir
	dir      string
	id       string
	data     store.FileData
}

func setupSweep(t *testing.T) sweepSetup {
	t.Helper()
	workDir := t.TempDir()
	storage, err := store.Open(t.Context(), store.Options{Dir: workDir, Logger: slog.New(slog.DiscardHandler)})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, storage.Close()) })
	contents, err := files.Open(workDir)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, contents.Close()) })
	data, err := contents.Keep(strings.NewReader("hello"), "a.txt")
	require.NoError(t, err)
	created, err := storage.CreateFile(t.Context(), rules.Who{Administrator: true}, store.NewFile{Name: "a.txt", Source: data})
	require.NoError(t, err)
	return sweepSetup{storage: storage, contents: contents, dir: filepath.Join(workDir, "files"),
		id: created["id"].(string), data: data}
}

func Test_sweepFiles(t *testing.T) {
	fixture := setupSweep(t)
	storage, contents, data, id := fixture.storage, fixture.contents, fixture.data, fixture.id
	admin := rules.Who{Administrator: true}
	noted := time.Now()

	require.NoError(t, sweepFiles(t.Context(), storage, contents, noted))
	_, err := storage.FindFile(t.Context(), id, admin)
	require.NoError(t, err)

	require.NoError(t, sweepFiles(t.Context(), storage, contents, noted.Add(23*time.Hour)))
	_, err = storage.FindFile(t.Context(), id, admin)
	require.NoError(t, err)
	_, err = contents.Open(data.Content)
	require.NoError(t, err)

	require.NoError(t, sweepFiles(t.Context(), storage, contents, noted.Add(25*time.Hour)))
	_, err = storage.FindFile(t.Context(), id, admin)
	assert.ErrorIs(t, err, store.ErrNotFound)
	_, err = contents.Open(data.Content)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func Test_sweepFiles_namedContent(t *testing.T) {
	fixture := setupSweep(t)
	admin := rules.Who{Administrator: true}
	now := time.Now()
	old := now.Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(fixture.dir, fixture.data.Content), old, old))

	require.NoError(t, sweepFiles(t.Context(), fixture.storage, fixture.contents, now))

	_, err := fixture.storage.FindFile(t.Context(), fixture.id, admin)
	require.NoError(t, err)
	reader, err := fixture.contents.Open(fixture.data.Content)
	require.NoError(t, err)
	assert.NoError(t, reader.Close())
}

func holdFile(t *testing.T, fixture sweepSetup) {
	t.Helper()
	put, err := schema.DecodeDefinition([]byte(`{"fields":[{"name":"title","type":"text"},{"name":"cover","type":"file"}],"api":true}`))
	require.NoError(t, err)
	_, version := fixture.storage.Current()
	_, err = fixture.storage.Change(t.Context(), store.SchemaChange{Change: schema.Change{Table: "items", Put: put}, Version: version})
	require.NoError(t, err)
	_, err = fixture.storage.Apply(t.Context(), rules.Who{Administrator: true}, []store.Write{
		{Op: store.Create, Table: "items", Values: store.Record{"title": "a", "cover": fixture.id}},
	})
	require.NoError(t, err)
}

func Test_sweepFiles_held(t *testing.T) {
	fixture := setupSweep(t)
	holdFile(t, fixture)
	admin := rules.Who{Administrator: true}
	now := time.Now()
	old := now.Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(fixture.dir, fixture.data.Content), old, old))

	for _, later := range []time.Duration{0, 23 * time.Hour, 25 * time.Hour} {
		require.NoError(t, sweepFiles(t.Context(), fixture.storage, fixture.contents, now.Add(later)))
		_, err := fixture.storage.FindFile(t.Context(), fixture.id, admin)
		require.NoError(t, err)
		reader, err := fixture.contents.Open(fixture.data.Content)
		require.NoError(t, err)
		assert.NoError(t, reader.Close())
	}
}

func Test_sweepFilesAfter_configuredDelay(t *testing.T) {
	fixture := setupSweep(t)
	admin := rules.Who{Administrator: true}
	noted := time.Now()
	ctx := t.Context()
	const threeDays = 72 * time.Hour

	require.NoError(t, sweepFilesAfter(ctx, fixture.storage, fixture.contents, noted, threeDays))
	require.NoError(t, sweepFilesAfter(ctx, fixture.storage, fixture.contents, noted.Add(48*time.Hour), threeDays))
	_, err := fixture.storage.FindFile(ctx, fixture.id, admin)
	require.NoError(t, err)
	_, err = fixture.contents.Open(fixture.data.Content)
	require.NoError(t, err)

	require.NoError(t, sweepFilesAfter(ctx, fixture.storage, fixture.contents, noted.Add(49*time.Hour), unheldDelay))
	_, err = fixture.storage.FindFile(ctx, fixture.id, admin)
	assert.ErrorIs(t, err, store.ErrNotFound)
	_, err = fixture.contents.Open(fixture.data.Content)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}
