package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupServedComponent(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s := setupStore(t, setupOptions(dir, setupComponent("lib", setupTable("lib_items", "title TEXT"))))
	name := setupCreateVersion(t, s)
	setupPutVersion(t, s, name, setupContent(setupVersionTable("a", "lib_items", "title")))
	setupCreate(t, s, "lib_items", Record{"title": "kept"})
	require.NoError(t, s.Close())
	return dir
}

func Test_Open_ComponentVersions(t *testing.T) {
	base := setupTable("lib_items", "title TEXT")
	cases := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{name: "a dropped column served is refused", file: "ALTER TABLE lib_items DROP COLUMN title", wantErr: true},
		{name: "a retyped column served is refused",
			file:    "ALTER TABLE lib_items RENAME COLUMN title TO former; ALTER TABLE lib_items ADD COLUMN title INTEGER",
			wantErr: true},
		{name: "an added column starts", file: "ALTER TABLE lib_items ADD COLUMN note TEXT"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := setupServedComponent(t)
			opts := setupOptions(dir, setupComponent("lib", base, c.file))
			if !c.wantErr {
				s := setupStore(t, opts)
				assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM pragma_table_info('lib_items') WHERE name = 'note'"))
				return
			}
			_, err := openScripts(opts)
			var served *schema.ServedError
			require.ErrorAs(t, err, &served)
			assert.Equal(t, []string{"v1"}, served.Versions)
			s := setupStore(t, setupOptions(dir, setupComponent("lib", base)))
			assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM lib_items WHERE title = 'kept'"))
		})
	}
}
