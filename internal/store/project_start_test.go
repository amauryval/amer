package store

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupStart(tb testing.TB) fstest.MapFS {
	tb.Helper()
	dir := tb.TempDir()
	s := setupStore(tb, setupOptions(dir))
	setupApply(tb, s, "items", fieldTitle)
	require.NoError(tb, s.Close())
	files := fstest.MapFS{}
	require.NoError(tb, setupStore(tb, setupProjectOptions(dir, Migrations{Files: files, Writer: projectWriter{files}})).Close())
	return files
}

func Test_Store_Project_Apply(t *testing.T) {
	t.Run("pending files apply in name order and set the version", func(t *testing.T) {
		dir := t.TempDir()
		files := setupMigrationFiles(map[string]string{firstFile: itemsScript, nextFile: indexScript})
		s := setupStore(t, setupProjectOptions(dir, Migrations{Files: files}))
		assert.Equal(t, 2, setupVersion(t, s))
		assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND name = 'items_a'"))
		require.NoError(t, s.Close())
		again := setupStore(t, setupProjectOptions(dir, Migrations{Files: files}))
		assert.Equal(t, 2, setupVersion(t, again))
	})
	t.Run("a file older than the last applied is applied", func(t *testing.T) {
		before, after := setupProjectSteps(t.TempDir(), map[string]string{nextFile: itemsScript},
			map[string]string{firstFile: indexScript})
		require.NoError(t, setupStore(t, before).Close())
		again := setupStore(t, after)
		assert.Equal(t, 2, setupVersion(t, again))
		assert.Equal(t, 1, setupCount(t, again, "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND name = 'items_a'"))
	})
	t.Run("a failing file undoes the files before it", func(t *testing.T) {
		dir := t.TempDir()
		setupRefusal(t, setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(map[string]string{
			firstFile: itemsScript, nextFile: "nonsense;",
		})}), nextFile, "step 1")
		again := setupStore(t, setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(map[string]string{firstFile: itemsScript})}))
		assert.Equal(t, 1, setupVersion(t, again))
	})
}

func Test_Store_Project_Recorded(t *testing.T) {
	cases := []struct {
		name        string
		next        map[string]string
		wantErr     string
		wantVersion int
	}{
		{name: "an applied file modified is refused", next: map[string]string{firstFile: setupTable("items", "a TEXT", "b TEXT") + ";"},
			wantErr: "modified since it was applied"},
		{name: "an applied file missing while others are pending is refused", next: map[string]string{nextFile: indexScript},
			wantErr: "bring it back"},
		{name: "an applied file missing with nothing pending only opens", next: map[string]string{}, wantVersion: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			before := setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(map[string]string{firstFile: itemsScript})})
			require.NoError(t, setupStore(t, before).Close())
			after := setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(c.next)})
			if c.wantErr != "" {
				setupRefusal(t, after, firstFile, c.wantErr)
				return
			}
			assert.Equal(t, c.wantVersion, setupVersion(t, setupStore(t, after)))
		})
	}
}

func Test_Store_Project_First(t *testing.T) {
	t.Run("a start written for the structure in place", func(t *testing.T) {
		dir := t.TempDir()
		s := setupStore(t, setupOptions(dir))
		setupApply(t, s, "items", fieldTitle)
		want, version := setupSchema(s), setupVersion(t, s)
		require.NoError(t, s.Close())
		files := fstest.MapFS{}
		written := setupStore(t, setupProjectOptions(dir, Migrations{Files: files, Writer: projectWriter{files}}))
		assert.Equal(t, version, setupVersion(t, written))
		require.NoError(t, written.Close())
		assert.True(t, strings.HasSuffix(setupStartName(t, files), "_start.sql"))
		again := setupStore(t, setupProjectOptions(dir, Migrations{Files: files, Writer: projectWriter{files}}))
		assert.Equal(t, version, setupVersion(t, again))
		fresh := setupStore(t, setupProjectOptions(t.TempDir(), Migrations{Files: files}))
		assert.Equal(t, want, setupSchema(fresh))
		assert.Equal(t, version, setupVersion(t, fresh))
	})
	t.Run("a first start matching the structure is taken as applied", func(t *testing.T) {
		files := setupStart(t)
		dir := t.TempDir()
		s := setupStore(t, setupOptions(dir))
		setupApply(t, s, "items", fieldTitle)
		require.NoError(t, s.Close())
		taken := setupStore(t, setupProjectOptions(dir, Migrations{Files: files}))
		assert.Equal(t, 1, setupVersion(t, taken))
		require.NoError(t, taken.Close())
		assert.Equal(t, 1, setupVersion(t, setupStore(t, setupProjectOptions(dir, Migrations{Files: files}))))
	})
	t.Run("a first start differing from the structure is refused naming the table", func(t *testing.T) {
		files := setupStart(t)
		dir := t.TempDir()
		s := setupStore(t, setupOptions(dir))
		setupApply(t, s, "items", fieldTitle, fieldNumber)
		require.NoError(t, s.Close())
		setupRefusal(t, setupProjectOptions(dir, Migrations{Files: files}), setupStartName(t, files), "items")
	})
	t.Run("nothing recorded when none is given, so other files are refused", func(t *testing.T) {
		dir := t.TempDir()
		s := setupStore(t, setupOptions(dir))
		setupApply(t, s, "items", fieldTitle)
		require.NoError(t, s.Close())
		setupRefusal(t, setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(map[string]string{firstFile: itemsScript})}),
			firstFile, "no migration was applied")
	})
}

func Test_Store_Project_Losses(t *testing.T) {
	dropCounted := `DROP TABLE items; /* amer {"counts":{"items":"SELECT count(*) FROM items"}} */`
	dropAccepted := `DROP TABLE items; /* amer {"counts":{"items":"SELECT count(*) FROM items"},"accept_loss":true} */`
	cases := []struct {
		name    string
		next    string
		wantErr string
	}{
		{name: "a loss refused without accept_loss", next: dropCounted, wantErr: `2 records would lose a value of "items"`},
		{name: "a loss accepted with accept_loss", next: dropAccepted},
		{name: "a count that writes is refused", next: `/* amer {"counts":{"items":"DELETE FROM items"}} */`, wantErr: "readonly"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before, after := setupProjectSteps(t.TempDir(), map[string]string{firstFile: itemsScript},
				map[string]string{nextFile: c.next})
			s := setupStore(t, before)
			setupCreate(t, s, "items", Record{"a": "x"})
			setupCreate(t, s, "items", Record{"a": "y"})
			require.NoError(t, s.Close())
			if c.wantErr != "" {
				setupRefusal(t, after, nextFile, c.wantErr)
				assert.Equal(t, 2, setupCount(t, setupStore(t, before), "SELECT count(*) FROM items"))
				return
			}
			assert.Equal(t, 2, setupVersion(t, setupStore(t, after)))
		})
	}
}

func Test_Store_Project_Renames(t *testing.T) {
	cases := []struct {
		name    string
		next    string
		wantErr string
	}{
		{name: "a missing table", next: `/* amer {"rename":{"from":"nothing","to":"other"}} */`, wantErr: `rename: no table "nothing"`},
		{name: "a component table", next: `/* amer {"rename":{"from":"lib_items","to":"other"}} */`, wantErr: "its component alone changes it"},
		{name: "a name already taken", next: `/* amer {"rename":{"from":"items","to":"others"}} */`, wantErr: "others"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before, after := setupProjectSteps(t.TempDir(),
				map[string]string{firstFile: setupTable("others", "a TEXT") + ";\n" + itemsScript},
				map[string]string{nextFile: c.next}, libSeries)
			require.NoError(t, setupStore(t, before).Close())
			setupRefusal(t, after, nextFile, c.wantErr)
		})
	}
}
