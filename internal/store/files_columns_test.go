package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func Test_Store_UpdateFile_columns(t *testing.T) {
	cases := []struct {
		name  string
		steps []FileEdit
		want  map[string]schema.Type
	}{
		{name: "a type kept", steps: []FileEdit{
			{Columns: map[string]*schema.Type{"n": ptr(schema.Integer)}}},
			want: map[string]schema.Type{"n": schema.Integer}},
		{name: "a nil type removes that one alone", steps: []FileEdit{
			{Columns: map[string]*schema.Type{"n": ptr(schema.Integer), "t": ptr(schema.Text)}},
			{Columns: map[string]*schema.Type{"n": nil}}},
			want: map[string]schema.Type{"t": schema.Text}},
		{name: "every type removed", steps: []FileEdit{
			{Columns: map[string]*schema.Type{"n": ptr(schema.Integer)}},
			{Columns: map[string]*schema.Type{"n": nil}}},
			want: map[string]schema.Type{}},
		{name: "another content forgets all", steps: []FileEdit{
			{Columns: map[string]*schema.Type{"n": ptr(schema.Integer)}},
			{Source: setupNewFile("b.png", false).Source}},
			want: map[string]schema.Type{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			id := setupFile(t, s, admin, false)
			var err error
			var updated Record
			for _, step := range c.steps {
				updated, err = s.UpdateFile(context.Background(), admin, id, 0, step)
				require.NoError(t, err)
			}

			found, err := s.FindFile(context.Background(), id, admin)
			require.NoError(t, err)
			page, err := s.ListFiles(context.Background(), setupQuery(t, "sort=name", nil))
			require.NoError(t, err)

			assert.EqualValues(t, len(c.steps)+1, updated[columnVersion])
			assert.NotContains(t, updated, schema.FileColumns)
			assert.Equal(t, c.want, found.Columns)
			assert.NotContains(t, found.Record, schema.FileColumns)
			require.Len(t, page.Items, 1)
			assert.NotContains(t, page.Items[0], schema.FileColumns)
		})
	}
}

func Test_Store_UpdateFile_columnsRefused(t *testing.T) {
	cases := []struct {
		name         string
		sender       rules.Who
		holds        []string
		by           rules.Who
		stale        bool
		wantErr      error
		wantConflict bool
	}{
		{name: "the sender while unheld", sender: sender, by: sender},
		{name: "the sender once held and openable", sender: sender, holds: []string{"open cover"}, by: sender, wantErr: ErrForbidden},
		{name: "the sender once held and not openable", sender: sender, holds: []string{"closed cover"}, by: sender, wantErr: ErrNotFound},
		{name: "a user who did not send it", sender: sender, by: stray, wantErr: ErrNotFound},
		{name: "the administrator once held", sender: sender, holds: []string{"closed cover"}, by: admin},
		{name: "a stale version", by: admin, stale: true, wantConflict: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			created := admin
			if c.sender.SignedIn() {
				created = c.sender
			}
			id := setupFile(t, s, created, false)
			for _, holder := range c.holds {
				setupHeld(t, s, holder, id)
			}
			base := int64(0)
			if c.stale {
				_, err := s.UpdateFile(context.Background(), admin, id, 0, FileEdit{Name: ptr("b.png")})
				require.NoError(t, err)
				base = 1
			}

			_, err := s.UpdateFile(context.Background(), c.by, id, base,
				FileEdit{Columns: map[string]*schema.Type{"n": ptr(schema.Integer)}})

			switch {
			case c.wantConflict:
				var conflict *ConflictError
				require.ErrorAs(t, err, &conflict)
				require.NotNil(t, conflict.Current)
				assert.NotContains(t, conflict.Current, schema.FileColumns)
				assert.NotContains(t, conflict.Current, schema.FileContent)
				assert.NotContains(t, conflict.Current, schema.FileSender)
			case c.wantErr != nil:
				assert.ErrorIs(t, err, c.wantErr)
			default:
				require.NoError(t, err)
			}
		})
	}
}

func Test_Store_Open_fileColumns(t *testing.T) {
	opts := setupFilesOptions(t)
	s := setupStore(t, opts)
	id := setupFile(t, s, admin, false)
	require.NoError(t, s.Close())
	db, err := sql.Open("sqlite", filepath.Join(opts.Dir, DatabaseFile))
	require.NoError(t, err)
	_, err = db.Exec("ALTER TABLE _files DROP COLUMN columns")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	reopened := setupStore(t, opts)
	found, err := reopened.FindFile(context.Background(), id, admin)
	require.NoError(t, err)
	assert.Equal(t, id, found.Record[columnID])
	_, err = reopened.UpdateFile(context.Background(), admin, id, 0,
		FileEdit{Columns: map[string]*schema.Type{"n": ptr(schema.Integer)}})
	require.NoError(t, err)
	found, err = reopened.FindFile(context.Background(), id, admin)
	require.NoError(t, err)
	assert.Equal(t, map[string]schema.Type{"n": schema.Integer}, found.Columns)
}
