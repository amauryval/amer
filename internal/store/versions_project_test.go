package store

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const versionsRules = `/* amer {"versions":{"v1":{"on":true,"tables":[{"name":"items","table":"items",` +
	`"fields":[{"name":"title","field":"title"}]}]}}} */`

func setupVersionsFlow(tb testing.TB, s *Store) {
	tb.Helper()
	setupChangeJSON(tb, s, "items", `{"api":true,"fields":[{"name":"title","type":"text"}]}`)
	setupCreateVersion(tb, s)
	setupChangeJSON(tb, s, "items", `{"api":true,"fields":[{"name":"titre","was":"title","type":"text"}]}`)
	setupChangeJSON(tb, s, "things", `{"was":"items","api":true,"fields":[{"name":"titre","type":"text"}]}`)
	setupDropVersion(tb, s, "v1")
	setupCreateVersion(tb, s)
}

func Test_Store_Versions_Titles(t *testing.T) {
	cases := []struct {
		name      string
		change    func(tb testing.TB, s *Store)
		wantTitle string
	}{
		{name: "a version created", wantTitle: "v1_create", change: func(tb testing.TB, s *Store) {
			setupServedBase(tb, s)
			setupCreateVersion(tb, s)
		}},
		{name: "a version changed", wantTitle: "v1_change", change: func(tb testing.TB, s *Store) {
			setupServedBase(tb, s)
			setupCreateVersion(tb, s)
			setupPutVersion(tb, s, "v1", schema.VersionContent{Tables: setupBaseTables()})
		}},
		{name: "a version dropped", wantTitle: "v1_drop", change: func(tb testing.TB, s *Store) {
			setupServedBase(tb, s)
			setupCreateVersion(tb, s)
			setupDropVersion(tb, s, "v1")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupWritten(t, dir))
			c.change(t, s)
			applied := setupMigrationRecords(t, s)
			require.NotEmpty(t, applied)
			_, title, _ := strings.Cut(applied[0].Name, "_")
			assert.Equal(t, c.wantTitle+".sql", title)
		})
	}
}

func Test_Store_Versions_Files(t *testing.T) {
	cases := []struct {
		name   string
		gather bool
		start  bool
	}{
		{name: "the files replayed"},
		{name: "the files gathered", gather: true},
		{name: "the files gathered into a start file", gather: true, start: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupWritten(t, dir))
			setupVersionsFlow(t, s)
			wantVersions := setupSchema(s).Versions
			applied := setupMigrationRecords(t, s)
			if c.gather {
				_, err := s.GatherMigrations(context.Background(), applied[len(applied)-1].Name)
				require.NoError(t, err)
			}
			require.NoError(t, s.Close())

			replayed := dir
			if c.start {
				replayed = t.TempDir()
				names := setupWrittenNames(t, dir)
				require.Len(t, names, 1)
				content, err := os.ReadFile(filepath.Join(dir, names[0]))
				require.NoError(t, err)
				require.NoError(t, disk.Dir(replayed).Write("20260101-000000_start.sql", content))
			}

			fresh := setupStore(t, setupWritten(t, replayed))

			assert.Equal(t, wantVersions, setupSchema(fresh).Versions)
			assert.Equal(t, "v3", setupCreateVersion(t, fresh))
		})
	}
}

func Test_Store_Versions_HandWritten(t *testing.T) {
	retyped := "ALTER TABLE items RENAME TO old_items;\n" + setupTable("items", "title INTEGER") + ";\n" +
		"INSERT INTO items (_rowid, id, created_at, updated_at, _version, title) " +
		"SELECT _rowid, id, created_at, updated_at, _version, title FROM old_items;\n" +
		"DROP TABLE old_items;"
	cases := []struct {
		name      string
		step      string
		wantErr   string
		wantField string
	}{
		{name: "a served field renamed without versions", step: "ALTER TABLE items RENAME COLUMN title TO titre;",
			wantErr: "served by the versions v1"},
		{name: "a served field dropped without versions", step: "ALTER TABLE items DROP COLUMN title;",
			wantErr: "served by the versions v1"},
		{name: "a served field retyped without versions", step: retyped, wantErr: "served by the versions v1"},
		{name: "a served field renamed with its version",
			step: "ALTER TABLE items RENAME COLUMN title TO titre; " +
				`/* amer {"versions":{"v1":{"on":true,"tables":[{"name":"items","table":"items",` +
				`"fields":[{"name":"title","field":"titre"}]}]}}} */`,
			wantField: "titre"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := setupMigrationFiles(map[string]string{
				firstFile: setupTable("items", "title TEXT") + ";\n" + versionsRules,
				nextFile:  c.step,
			})
			opts := setupProjectOptions(t.TempDir(), Migrations{Files: files})
			if c.wantErr != "" {
				setupRefusal(t, opts, nextFile, c.wantErr)
				return
			}

			s := setupStore(t, opts)

			version, standing := setupSchema(s).Named("", "v1")
			require.Equal(t, schema.FrozenVersion, standing)
			assert.Equal(t, []schema.VersionField{{Name: "title", Field: c.wantField}}, version.Tables[0].Fields)
		})
	}
}

func Test_Store_Versions_Component(t *testing.T) {
	script := setupTable("lib_items", "title TEXT") + ";\n" +
		`/* amer {"tables":{"lib_items":{"api":true}},"versions":{"v1":{"on":true,"tables":[]}}} */`

	_, err := openScripts(setupOptions(t.TempDir(), setupComponent("lib", script)))

	assert.ErrorContains(t, err, "a component says no version of the API")
}

func Test_Store_RetireVersions_Migrations(t *testing.T) {
	cases := []struct {
		name      string
		keep      string
		deleted   bool
		wantTitle string
	}{
		{name: "deprecated", keep: "v2", wantTitle: "versions_deprecate"},
		{name: "deleted", keep: "v2", deleted: true, wantTitle: "versions_drop"},
		{name: "nothing to retire writes none", keep: "v1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupWritten(t, dir))
			setupServedBase(t, s)
			setupCreateVersion(t, s)
			setupCreateVersion(t, s)
			before := setupMigrationRecords(t, s)

			_, _, err := s.RetireVersions(context.Background(), setupRetireChange(setupVersion(t, s), c.keep, c.deleted))

			require.NoError(t, err)
			applied := setupMigrationRecords(t, s)
			if c.wantTitle == "" {
				assert.Equal(t, before, applied)
				return
			}
			added := setupAddedNames(applied, before)
			require.Len(t, added, 1)
			_, title, _ := strings.Cut(added[0], "_")
			assert.Equal(t, c.wantTitle+".sql", title)
			wantVersions := setupSchema(s).Versions
			require.NoError(t, s.Close())

			fresh := setupStore(t, setupWritten(t, dir))

			assert.Equal(t, wantVersions, setupSchema(fresh).Versions)
		})
	}
}

func setupAddedNames(applied, before []MigrationRecord) []string {
	known := setupRecordNames(before)
	added := []string{}
	for _, record := range applied {
		if !slices.Contains(known, record.Name) {
			added = append(added, record.Name)
		}
	}
	return added
}
