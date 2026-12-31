package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amauryval/amer/internal/disk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupGatherChanges(tb testing.TB, s *Store) {
	tb.Helper()
	setupApply(tb, s, "items", fieldTitle)
	setupApply(tb, s, "items", fieldTitle, fieldNumber)
	setupApply(tb, s, "items", fieldTitle, fieldNumber, `{"name":"tags","type":"text"}`)
	setupApply(tb, s, "items", fieldTitle, fieldNumber, `{"name":"tags","type":"text"}`, `{"name":"x","type":"text"}`)
}

func Test_Store_GatherMigrations(t *testing.T) {
	cases := []struct {
		name      string
		fromIndex int
		gathered  bool
	}{
		{name: "from the third latest", fromIndex: 2, gathered: true},
		{name: "from the latest", fromIndex: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			opts := setupWritten(t, dir)
			s := setupStore(t, opts)
			setupGatherChanges(t, s)
			applied := setupMigrationRecords(t, s)
			wantSchema := setupSchema(s)
			from := applied[c.fromIndex].Name
			want := from
			if c.gathered {
				stamp, _, _ := strings.Cut(from, "_")
				want = stamp + "_change.sql"
			}
			wantNames := append([]string{want}, setupRecordNames(applied[c.fromIndex+1:])...)

			name, err := s.GatherMigrations(context.Background(), from)

			require.NoError(t, err)
			assert.Equal(t, want, name)
			assert.Equal(t, wantNames, setupRecordNames(setupMigrationRecords(t, s)))
			assert.ElementsMatch(t, wantNames, setupWrittenNames(t, dir))
			assert.Equal(t, wantSchema, setupSchema(s))

			require.NoError(t, s.Close())
			s = setupStore(t, opts)

			assert.Equal(t, wantNames, setupRecordNames(setupMigrationRecords(t, s)))
			assert.ElementsMatch(t, wantNames, setupWrittenNames(t, dir))

			fresh := setupStore(t, setupWithMigrations(t, Migrations{Files: os.DirFS(dir)}))
			assert.Equal(t, wantSchema, setupSchema(fresh))
		})
	}
}

func Test_Store_GatherMigrations_Start(t *testing.T) {
	dir := t.TempDir()
	start := "20260101-000000_start.sql"
	require.NoError(t, disk.Dir(dir).Write(start, []byte(setupTable("items", "title TEXT"))))
	s := setupStore(t, setupWritten(t, dir))
	setupApply(t, s, "items", fieldTitle, fieldNumber)
	setupApply(t, s, "items", fieldTitle, fieldNumber, `{"name":"tags","type":"text"}`)
	wantSchema := setupSchema(s)
	applied := setupMigrationRecords(t, s)
	require.Len(t, applied, 3)

	name, err := s.GatherMigrations(context.Background(), applied[2].Name)

	require.NoError(t, err)
	assert.Equal(t, start, name)
	assert.Equal(t, []string{start}, setupRecordNames(setupMigrationRecords(t, s)))
	assert.Equal(t, []string{start}, setupWrittenNames(t, dir))
	fresh := setupStore(t, setupWithMigrations(t, Migrations{Files: os.DirFS(dir)}))
	assert.Equal(t, wantSchema, setupSchema(fresh))
}

func Test_Store_GatherMigrations_Refused(t *testing.T) {
	cases := []struct {
		name    string
		writer  bool
		wantErr error
	}{
		{name: "an unknown migration", writer: true, wantErr: ErrNotFound},
		{name: "no writer", wantErr: ErrNotWritable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			opts := setupWritten(t, dir)
			s := setupStore(t, opts)
			setupGatherChanges(t, s)
			require.NoError(t, s.Close())
			if !c.writer {
				opts.Migrations.Writer = nil
			}
			s = setupStore(t, opts)

			_, err := s.GatherMigrations(context.Background(), "20000101-000000_nothing.sql")

			assert.ErrorIs(t, err, c.wantErr)
			assert.Len(t, setupWrittenNames(t, dir), 4)
		})
	}
}

func Test_Store_GatherMigrations_KeepsEditedFile(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupWritten(t, dir))
	setupGatherChanges(t, s)
	before := setupMigrationRecords(t, s)
	names := setupWrittenNames(t, dir)
	path := filepath.Join(dir, before[0].Name)
	original, err := os.ReadFile(path)
	require.NoError(t, err)
	edited := append(original, []byte("\n-- local edit\n")...)
	require.NoError(t, os.WriteFile(path, edited, 0o644))

	_, err = s.GatherMigrations(t.Context(), before[2].Name)

	require.ErrorContains(t, err, "modified since it was applied")
	assert.Equal(t, before, setupMigrationRecords(t, s))
	assert.Equal(t, names, setupWrittenNames(t, dir))
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, edited, after)
}
