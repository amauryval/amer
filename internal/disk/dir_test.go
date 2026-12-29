package disk

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFiles(tb testing.TB, dir string, names ...string) {
	tb.Helper()
	if len(names) == 0 {
		return
	}
	require.NoError(tb, os.MkdirAll(dir, 0o750))
	for _, name := range names {
		require.NoError(tb, os.WriteFile(filepath.Join(dir, name), []byte("old"), 0o600))
	}
}

func setupNames(tb testing.TB, dir string) []string {
	tb.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(tb, err)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func Test_Dir_Write(t *testing.T) {
	cases := []struct {
		name   string
		former []string
	}{
		{name: "the directory is created"},
		{name: "a file of the same name is replaced", former: []string{"0001.sql"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "migrations")
			setupFiles(t, dir, c.former...)

			require.NoError(t, Dir(dir).Write("0001.sql", []byte("new")))

			content, err := os.ReadFile(filepath.Join(dir, "0001.sql"))
			require.NoError(t, err)
			assert.Equal(t, "new", string(content))
			assert.Equal(t, []string{"0001.sql"}, setupNames(t, dir))
		})
	}
}

func Test_Dir_Replace(t *testing.T) {
	cases := []struct {
		name    string
		former  []string
		removed []string
		want    []string
	}{
		{name: "only the new file is left", former: []string{"a.sql", "b.sql"},
			removed: []string{"a.sql", "b.sql"}, want: []string{"c.sql"}},
		{name: "a former file already absent is no error", former: []string{"a.sql"},
			removed: []string{"a.sql", "absent.sql"}, want: []string{"c.sql"}},
		{name: "a file not removed stays", former: []string{"a.sql", "b.sql"},
			removed: []string{"a.sql"}, want: []string{"b.sql", "c.sql"}},
		{name: "the directory is created", want: []string{"c.sql"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "migrations")
			setupFiles(t, dir, c.former...)

			require.NoError(t, Dir(dir).Replace(c.removed, "c.sql", []byte("new")))

			content, err := os.ReadFile(filepath.Join(dir, "c.sql"))
			require.NoError(t, err)
			assert.Equal(t, "new", string(content))
			assert.Equal(t, c.want, setupNames(t, dir))
		})
	}
}

func Test_Dir_Remove(t *testing.T) {
	cases := []struct {
		name   string
		remove string
		want   []string
	}{
		{name: "a file is removed", remove: "a.sql", want: []string{}},
		{name: "a file not there is no error", remove: "absent.sql", want: []string{"a.sql"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			setupFiles(t, dir, "a.sql")

			require.NoError(t, Dir(dir).Remove(c.remove))

			assert.Equal(t, c.want, setupNames(t, dir))
		})
	}
}
