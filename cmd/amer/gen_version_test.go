package main

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func setupServedData(t *testing.T) {
	t.Helper()
	s, err := store.Open(t.Context(), store.Options{Dir: "data"})
	require.NoError(t, err)
	definition, err := schema.DecodeDefinition([]byte(`{"api":true,"fields":[{"name":"heading","type":"text"}]}`))
	require.NoError(t, err)
	version := setupDescribed(t, s)
	_, err = s.Change(t.Context(), store.SchemaChange{Change: schema.Change{Table: "posts", Put: definition}, Version: version})
	require.NoError(t, err)
	name, _, err := s.CreateVersion(t.Context(), store.SchemaChange{
		Change: schema.Change{API: &schema.VersionChange{}}, Version: setupDescribed(t, s)})
	require.NoError(t, err)
	content := schema.VersionContent{On: true, Tables: []schema.VersionTable{{Name: "a", Table: "posts",
		Fields: []schema.VersionField{{Name: "title", Field: "heading"}}}}}
	_, err = s.Change(t.Context(), store.SchemaChange{
		Change: schema.Change{API: &schema.VersionChange{Name: name, Put: &content}}, Version: setupDescribed(t, s)})
	require.NoError(t, err)
	require.NoError(t, s.Close())
}

func setupDescribed(t *testing.T, s *store.Store) int {
	t.Helper()
	described, err := s.Describe(t.Context())
	require.NoError(t, err)
	return described.Version
}

func Test_run_genVersion(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "a frozen version's client is written", args: []string{"-api", "v1"}, want: "/api/v1/table/"},
		{name: "the current version's client is written under its number", args: []string{"-api", "v2"}, want: "/api/v2/table/"},
		{name: "an unknown version leaves the former client", args: []string{"-api", "v9"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupDefaultLogger(t)
			setupEnv(t, nil)
			t.Chdir(t.TempDir())
			setupServedData(t)
			require.NoError(t, os.WriteFile("client.ts", []byte("former"), 0o644))

			err := run(append([]string{"gen", "-workdir", "data", "-out", "client.ts"}, c.args...), io.Discard)

			content, readErr := os.ReadFile("client.ts")
			require.NoError(t, readErr)
			if c.wantErr {
				assert.Error(t, err)
				assert.Equal(t, "former", string(content))
				return
			}
			require.NoError(t, err)
			assert.Contains(t, string(content), c.want)
		})
	}
}

func Test_run_apiOnOtherCommand(t *testing.T) {
	setupEnv(t, nil)

	err := run([]string{"serve", "-api", "v1"}, io.Discard)

	assert.ErrorIs(t, err, errUsage)
}
