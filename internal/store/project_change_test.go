package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingWriter struct {
	disk.Dir
}

func (failingWriter) Write(string, []byte) error {
	return errors.New("the disk is full")
}

func setupWithMigrations(tb testing.TB, migrations Migrations) Options {
	tb.Helper()
	opts := setupOptions(tb.TempDir())
	opts.Migrations = migrations
	return opts
}

func setupWritten(tb testing.TB, dir string) Options {
	tb.Helper()
	return setupWithMigrations(tb, Migrations{Files: os.DirFS(dir), Writer: disk.Dir(dir)})
}

func setupMigrationRecords(tb testing.TB, s *Store) []MigrationRecord {
	tb.Helper()
	list, err := s.ListMigrations(context.Background())
	require.NoError(tb, err)
	return list.Applied
}

func setupRecordNames(records []MigrationRecord) []string {
	names := []string{}
	for _, record := range records {
		names = append(names, record.Name)
	}
	return names
}

func setupWrittenNames(tb testing.TB, dir string) []string {
	tb.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(tb, err)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func setupChangeJSON(tb testing.TB, s *Store, table, definition string) int {
	tb.Helper()
	return setupChanged(tb, s, setupPutJSON(tb, setupVersion(tb, s), table, definition))
}

func setupFunctionAccess(tb testing.TB, s *Store, function string, access schema.FunctionAccess) int {
	tb.Helper()
	return setupChanged(tb, s, SchemaChange{
		Change:  schema.Change{Function: function, Access: access},
		Version: setupVersion(tb, s),
	})
}

func setupPublished(where string) string {
	return `{"fields":[{"name":"title","type":"text"}],"api":true,"public":{"fields":["title"]` + where + `}}`
}

func Test_Store_Change_Titles(t *testing.T) {
	cases := []struct {
		name      string
		change    func(tb testing.TB, s *Store)
		wantTitle string
	}{
		{name: "a table created", wantTitle: "items_create", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
		}},
		{name: "a table dropped", wantTitle: "items_drop", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChanged(tb, s, setupDrop(setupVersion(tb, s), "items"))
		}},
		{name: "a table renamed", wantTitle: "items_rename_to_things", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChangeJSON(tb, s, "things", `{"was":"items","fields":[{"name":"title","type":"text"}]}`)
		}},
		{name: "a field added", wantTitle: "items_add_tags", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupApply(tb, s, "items", fieldTitle, `{"name":"tags","type":"text"}`)
		}},
		{name: "a field dropped", wantTitle: "items_drop_x", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle, `{"name":"x","type":"text"}`)
			setupApply(tb, s, "items", fieldTitle)
		}},
		{name: "a field renamed", wantTitle: "items_rename_nom_to_titre", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", `{"name":"nom","type":"text"}`)
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"titre","was":"nom","type":"text"}]}`)
		}},
		{name: "a field type changed", wantTitle: "items_change", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"title","type":"integer"}]}`)
		}},
		{name: "several fields changed", wantTitle: "items_change", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle, `{"name":"x","type":"text"}`)
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"tags","type":"text"}]}`)
		}},
		{name: "a table opened to the api", wantTitle: "things_access", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "things", fieldTitle)
			setupChangeJSON(tb, s, "things", `{"fields":[{"name":"title","type":"text"}],"api":true}`)
		}},
		{name: "a function's access", wantTitle: "function_contact", change: func(tb testing.TB, s *Store) {
			setupFunctionAccess(tb, s, "contact", schema.FunctionAccess{Roles: []string{"editor"}})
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
			assert.Contains(t, setupWrittenNames(t, dir), applied[0].Name)
		})
	}
}

func Test_Store_Change_Files(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupWritten(t, dir))
	start := time.Now().UTC().Truncate(time.Second)
	setupApply(t, s, "items", fieldTitle)
	setupApply(t, s, "items", fieldTitle, fieldNumber)
	setupApply(t, s, "items", fieldTitle, fieldNumber, `{"name":"tags","type":"text"}`)
	applied := setupMigrationRecords(t, s)
	require.Len(t, applied, 3)
	stamps := make([]time.Time, len(applied))
	for i, record := range applied {
		at, err := timeOf(record.Name)
		require.NoError(t, err)
		stamps[i] = at
	}
	assert.True(t, stamps[0].After(stamps[1]))
	assert.True(t, stamps[1].After(stamps[2]))
	assert.False(t, stamps[2].Before(start))
	assert.ElementsMatch(t, setupRecordNames(applied), setupWrittenNames(t, dir))
}

func Test_Store_Change_AcceptLoss(t *testing.T) {
	cases := []struct {
		name     string
		change   func(tb testing.TB, s *Store)
		wantLoss bool
	}{
		{name: "a value lost by a type change", wantLoss: true, change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupCreatedID(tb, s, "items", Record{"title": "x"})
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"title","type":"integer"}]}`)
		}},
		{name: "a table dropped with records", wantLoss: true, change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupCreatedID(tb, s, "items", Record{"title": "x"})
			setupChanged(tb, s, setupDrop(setupVersion(tb, s), "items"))
		}},
		{name: "a field added", change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupCreatedID(tb, s, "items", Record{"title": "x"})
			setupApply(tb, s, "items", fieldTitle, fieldNumber)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupWritten(t, dir))
			c.change(t, s)
			applied := setupMigrationRecords(t, s)
			require.NotEmpty(t, applied)
			content, err := os.ReadFile(filepath.Join(dir, applied[0].Name))
			require.NoError(t, err)
			assert.Equal(t, c.wantLoss, strings.Contains(string(content), "accept_loss"))
		})
	}
}

func Test_Store_Change_RoundTrip(t *testing.T) {
	cases := []struct {
		name  string
		steps func(tb testing.TB, s *Store)
	}{
		{name: "a table created", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle, fieldNumber)
		}},
		{name: "a type change losing values", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupCreatedID(tb, s, "items", Record{"title": "x"})
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"title","type":"integer"}]}`)
		}},
		{name: "a field renamed", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"titre","was":"title","type":"text"}]}`)
		}},
		{name: "a list of relations renamed", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "parents", fieldTitle)
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"owners","type":"relations","table":"parents"}]}`)
			setupChangeJSON(tb, s, "items",
				`{"fields":[{"name":"guardians","was":"owners","type":"relations","table":"parents"}]}`)
		}},
		{name: "a table renamed", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChangeJSON(tb, s, "things", `{"was":"items","fields":[{"name":"title","type":"text"}]}`)
		}},
		{name: "a table dropped", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChanged(tb, s, setupDrop(setupVersion(tb, s), "items"))
		}},
		{name: "rules of visitors, roles and realtime", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChangeJSON(tb, s, "items", `{"fields":[{"name":"title","type":"text"}],"api":true,`+
				`"public":{"fields":["title"],"where":{"title":"a"}},"roles":{"editor":"write"},"realtime":true}`)
		}},
		{name: "a value holding comment markers and a step line", steps: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "items", fieldTitle)
			setupChangeJSON(tb, s, "items", setupPublished(`,"where":{"title":"a */ -- b\n-- amer: step\nc"}`))
		}},
		{name: "functions access", steps: func(tb testing.TB, s *Store) {
			setupFunctionAccess(tb, s, "contact", schema.FunctionAccess{Roles: []string{"editor"}})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupWritten(t, dir))
			c.steps(t, s)
			wantSchema, wantVersion := setupSchema(s), setupVersion(t, s)
			require.NoError(t, s.Close())

			fresh := setupStore(t, setupWithMigrations(t, Migrations{Files: os.DirFS(dir)}))

			assert.Equal(t, wantSchema, setupSchema(fresh))
			assert.Equal(t, wantVersion, setupVersion(t, fresh))
		})
	}
}

func Test_Store_Change_Unrecorded(t *testing.T) {
	cases := []struct {
		name    string
		change  func(tb testing.TB, s *Store) SchemaChange
		wantErr bool
	}{
		{name: "a change refused by the schema", wantErr: true, change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPutJSON(tb, setupVersion(tb, s), "items",
				`{"fields":[{"name":"title","type":"text"}],"public":{"fields":["missing"]}}`)
		}},
		{name: "a change made from a former version", wantErr: true, change: func(tb testing.TB, _ *Store) SchemaChange {
			return setupPut(tb, 0, "items", fieldTitle, fieldNumber)
		}},
		{name: "a change of nothing", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "items", fieldTitle)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, setupWritten(t, dir))
			setupApply(t, s, "items", fieldTitle)
			before := setupMigrationRecords(t, s)
			files := setupWrittenNames(t, dir)

			_, err := s.Change(context.Background(), c.change(t, s))

			if c.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, before, setupMigrationRecords(t, s))
			assert.Equal(t, files, setupWrittenNames(t, dir))
		})
	}
}

func Test_Store_Change_FailingWriter(t *testing.T) {
	dir := t.TempDir()
	opts := setupWritten(t, dir)
	s := setupStore(t, opts)
	setupApply(t, s, "items", fieldTitle)
	require.NoError(t, s.Close())
	opts.Migrations.Writer = failingWriter{disk.Dir(dir)}
	s = setupStore(t, opts)
	before := setupDescribed(t, s)

	_, err := s.Change(context.Background(), setupPut(t, before.Version, "items", fieldTitle, fieldNumber))

	require.Error(t, err)
	assert.Equal(t, before, setupDescribed(t, s))
	assert.Len(t, setupMigrationRecords(t, s), 1)
	assert.Len(t, setupWrittenNames(t, dir), 1)
}

func Test_Store_ListMigrations(t *testing.T) {
	cases := []struct {
		name        string
		writer      bool
		wantMissing bool
	}{
		{name: "migrations given and written", writer: true},
		{name: "migrations given without a writer", wantMissing: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			migrations := Migrations{Files: os.DirFS(dir)}
			if c.writer {
				migrations.Writer = disk.Dir(dir)
			}
			s := setupStore(t, setupWithMigrations(t, migrations))
			setupApply(t, s, "items", fieldTitle)

			list, err := s.ListMigrations(context.Background())

			require.NoError(t, err)
			require.Len(t, list.Applied, 1)
			assert.True(t, list.Given)
			assert.Equal(t, c.writer, list.Written)
			assert.Equal(t, c.wantMissing, list.Applied[0].Missing)
			assert.Equal(t, MigrationFromAdmin, list.Applied[0].Origin)
			assert.Equal(t, c.writer, len(setupWrittenNames(t, dir)) == 1)
		})
	}
}

func Test_Store_Change_WithoutMigrations(t *testing.T) {
	dir := t.TempDir()
	opts := setupWritten(t, dir)
	s := setupStore(t, opts)
	setupApply(t, s, "items", fieldTitle)
	require.NoError(t, s.Close())
	opts.Migrations = Migrations{}
	s = setupStore(t, opts)

	setupApply(t, s, "items", fieldTitle, fieldNumber)

	list, err := s.ListMigrations(context.Background())
	require.NoError(t, err)
	assert.False(t, list.Given)
	assert.False(t, list.Written)
	assert.Len(t, list.Applied, 2)
	assert.Len(t, setupWrittenNames(t, dir), 1)
}

func Test_Store_MigrationText(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupWritten(t, dir))
	setupApply(t, s, "items", fieldTitle)
	applied := setupMigrationRecords(t, s)
	written, err := os.ReadFile(filepath.Join(dir, applied[0].Name))
	require.NoError(t, err)
	cases := []struct {
		name      string
		migration string
		wantText  string
		wantErr   error
	}{
		{name: "a migration applied", migration: applied[0].Name, wantText: string(written)},
		{name: "a name none has", migration: "20000101-000000_nothing.sql", wantErr: ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text, err := s.MigrationText(context.Background(), c.migration)
			assert.ErrorIs(t, err, c.wantErr)
			assert.Equal(t, c.wantText, text)
		})
	}
}

func Test_Store_Change_Opened(t *testing.T) {
	cases := []struct {
		name   string
		change func(tb testing.TB, s *Store)
		want   []string
	}{
		{name: "a table made public", want: []string{"things", "things.title"}, change: func(tb testing.TB, s *Store) {
			setupApply(tb, s, "things", fieldTitle)
			setupChangeJSON(tb, s, "things", setupPublished(""))
		}},
		{name: "a public filter changed", want: []string{"things"}, change: func(tb testing.TB, s *Store) {
			setupChangeJSON(tb, s, "things", setupPublished(`,"where":{"title":"a"}`))
			setupChangeJSON(tb, s, "things", setupPublished(`,"where":{"title":"b"}`))
		}},
		{name: "a public filter removed", want: []string{"things"}, change: func(tb testing.TB, s *Store) {
			setupChangeJSON(tb, s, "things", setupPublished(`,"where":{"title":"a"}`))
			setupChangeJSON(tb, s, "things", setupPublished(""))
		}},
		{name: "a public filter only gained", want: []string{}, change: func(tb testing.TB, s *Store) {
			setupChangeJSON(tb, s, "things", setupPublished(""))
			setupChangeJSON(tb, s, "things", setupPublished(`,"where":{"title":"a"}`))
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupWritten(t, t.TempDir()))
			c.change(t, s)
			applied := setupMigrationRecords(t, s)
			require.NotEmpty(t, applied)
			assert.Equal(t, c.want, applied[0].Opened)
		})
	}
}
