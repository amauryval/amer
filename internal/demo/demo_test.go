package demo

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

var errDiagram = errors.New("the diagram refused")

type fakeContents struct{}

func (fakeContents) Keep(_ io.Reader, name string) (store.FileData, error) {
	kinds := map[string]string{".png": "image/png", ".txt": "text/plain", ".pdf": "application/pdf",
		".csv": files.TypeCSV, ".parquet": files.TypeParquet}
	return store.FileData{Content: name, Type: kinds[path.Ext(name)], Digest: name, Size: 1, Width: 160, Height: 240}, nil
}

type failingDiagram struct{ Store }

func (failingDiagram) WriteDiagram(context.Context, map[string]store.Place) (map[string]store.Place, error) {
	return nil, errDiagram
}

func setupStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), store.Options{Dir: t.TempDir(), Logger: slog.New(slog.DiscardHandler)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func setupDescribe(t *testing.T, s *store.Store) store.Description {
	t.Helper()
	description, err := s.Describe(t.Context())
	require.NoError(t, err)
	return description
}

func setupTable(t *testing.T, s *store.Store, name string) {
	t.Helper()
	_, err := s.Change(t.Context(), store.SchemaChange{
		Change: schema.Change{
			Table: name,
			Put:   &schema.Definition{API: true, Fields: []schema.FieldDefinition{field("title", schema.Text)}},
		},
		Version: setupDescribe(t, s).Version,
	})
	require.NoError(t, err)
}

func Test_Load_refused(t *testing.T) {
	s := setupStore(t)
	setupTable(t, s, "items")
	before := setupDescribe(t, s)

	_, err := Load(t.Context(), Target{Store: s, Contents: fakeContents{}}, time.Now())

	assert.ErrorIs(t, err, ErrNotEmpty)
	assert.Equal(t, before, setupDescribe(t, s))
}

func Test_Load_failure(t *testing.T) {
	s := setupStore(t)

	_, err := Load(t.Context(), Target{Store: failingDiagram{s}, Contents: fakeContents{}}, time.Now())

	assert.ErrorIs(t, err, errDiagram)
	assert.Empty(t, setupDescribe(t, s).Tables)
	contents, err := s.FileContents(t.Context())
	require.NoError(t, err)
	assert.Empty(t, contents)
}
