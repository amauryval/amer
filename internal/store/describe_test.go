package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupDescribed(tb testing.TB, s *Store) Description {
	tb.Helper()
	described, err := s.Describe(context.Background())
	require.NoError(tb, err)
	return described
}

func setupSchema(s *Store) *schema.Schema {
	current, _ := s.Current()
	return current
}

func setupDescribeStore(tb testing.TB) (Options, *Store) {
	tb.Helper()
	opts := setupChangeOptions(tb)
	s := setupStore(tb, opts)
	setupApply(tb, s, "parents", fieldTitle)
	setupApply(tb, s, "items", fieldTitle, fieldNumber,
		`{"name":"parent","type":"relation","table":"parents"}`)
	setupCreatedID(tb, s, "items", Record{"title": "x", "n": 3})
	return opts, s
}

func Test_Store_Describe(t *testing.T) {
	opts, s := setupDescribeStore(t)
	want := setupDescribed(t, s)
	require.NoError(t, s.Close())

	reopened := setupStore(t, opts)

	assert.Equal(t, want, setupDescribed(t, reopened))
	assert.Equal(t, 1, want.Tables["items"].Records)
	assert.Empty(t, want.ReadOnly)
}

func Test_Store_Describe_Replay(t *testing.T) {
	opts, s := setupDescribeStore(t)
	want := setupDescribed(t, s)

	replayed := setupDescribed(t, setupStore(t, setupReplayOptions(t, opts)))

	assert.Equal(t, want.Version, replayed.Version)
	assert.Len(t, replayed.Tables, len(want.Tables))
	for name, table := range want.Tables {
		assert.Equal(t, table.Definition, replayed.Tables[name].Definition, "table %s", name)
	}
}
