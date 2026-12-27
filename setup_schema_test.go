package amer_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const itemsFields = `"fields":[{"name":"title","type":"text","unique":true}]`

func setupPut(t *testing.T, table, definition string) schema.Change {
	t.Helper()
	put, err := schema.DecodeDefinition([]byte(definition))
	require.NoError(t, err)
	return schema.Change{Table: table, Put: put}
}

// setupChanges makes the changes in the database of an instance that is not running.
func setupChanges(t *testing.T, options amer.Options, changes ...schema.Change) {
	t.Helper()
	s, err := store.Open(t.Context(), store.Options{Dir: options.WorkDir, Logger: options.Logger})
	require.NoError(t, err)
	_, version := s.Current()
	for _, change := range changes {
		version, err = s.Change(t.Context(), store.SchemaChange{Change: change, Version: version})
		require.NoError(t, err)
	}
	require.NoError(t, s.Close())
}
