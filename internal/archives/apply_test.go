package archives

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const contentID = "0190a6a4-6b5e-7c1a-9d3f-2e4b5c6d7e8f"

func Test_Apply(t *testing.T) {
	cases := []struct {
		name   string
		before map[string]string
		after  map[string]string
		gone   []string
	}{
		{
			name: "a restore whole, the database and its log still in place",
			before: map[string]string{
				"amer.db":                     "old",
				"amer.db-wal":                 "old wal",
				"amer.db-shm":                 "old shm",
				"cache/thumb.webp":            "thumbnail",
				"files/" + otherContentID:     "old content",
				"restored/amer.db":            "new",
				"restored/files/" + contentID: "restored content",
			},
			after: map[string]string{
				"amer.db":            "new",
				"files/" + contentID: "restored content",
			},
			gone: []string{"amer.db-wal", "amer.db-shm", "cache/thumb.webp", "files/" + otherContentID, "restored"},
		},
		{
			name: "a restore whose database is already moved keeps the log beside it",
			before: map[string]string{
				"amer.db":                     "new",
				"amer.db-wal":                 "new wal",
				"restored/files/" + contentID: "restored content",
			},
			after: map[string]string{
				"amer.db":            "new",
				"amer.db-wal":        "new wal",
				"files/" + contentID: "restored content",
			},
			gone: []string{"restored"},
		},
		{
			name: "a restore whose contents are already moved",
			before: map[string]string{
				"amer.db":            "old",
				"restored/amer.db":   "new",
				"files/" + contentID: "restored content",
			},
			after: map[string]string{
				"amer.db":            "new",
				"files/" + contentID: "restored content",
			},
			gone: []string{"restored"},
		},
		{
			name: "only the staging left, its data untouched",
			before: map[string]string{
				"amer.db":           "old",
				"restoring/amer.db": "half",
			},
			after: map[string]string{
				"amer.db": "old",
			},
			gone: []string{"restoring"},
		},
		{
			name:   "nothing left",
			before: map[string]string{"amer.db": "old"},
			after:  map[string]string{"amer.db": "old"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for path, text := range c.before {
				full := filepath.Join(dir, path)
				require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
				require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
			}

			require.NoError(t, Apply(dir))
			require.NoError(t, Apply(dir))

			for path, text := range c.after {
				data, err := os.ReadFile(filepath.Join(dir, path))
				require.NoError(t, err, path)
				assert.Equal(t, text, string(data), path)
			}
			for _, path := range c.gone {
				_, err := os.Stat(filepath.Join(dir, path))
				assert.ErrorIs(t, err, fs.ErrNotExist, path)
			}
		})
	}
}
