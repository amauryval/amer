package amer_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func setupTableMigration(name string) fstest.MapFS {
	return fstest.MapFS{"20260101-000000_" + name + ".sql": {Data: []byte(fmt.Sprintf(createTable, name) + ";\n" + fmt.Sprintf(`/* amer {"tables":{%q:{"api":true,"fields":{"title":{"type":"text"}},"public":{"fields":["title"],"where":{}}}}} */`, name))}}
}

func setupPublicItems(t *testing.T) amer.Options {
	t.Helper()
	options := setupOptions(t)
	setupChanges(t, options, setupPut(t, "items", `{`+itemsFields+`,"api":true,"public":{"fields":["title"],"where":{}}}`))
	return options
}

func Test_App_GenerateTypeScript_migrated(t *testing.T) {
	options := setupNewOptions(t)
	options.Migrations = setupTableMigration("notes")
	var written bytes.Buffer

	require.NoError(t, amer.New(options).GenerateTypeScript(t.Context(), &written))

	assert.Contains(t, written.String(), "export function createClient(")
	assert.Contains(t, written.String(), notesType)
	assert.NoDirExists(t, options.WorkDir)
}

func Test_App_GenerateTypeScript_migrationsWin(t *testing.T) {
	options := setupPublicItems(t)
	options.Migrations = setupTableMigration("notes")
	var written bytes.Buffer

	require.NoError(t, amer.New(options).GenerateTypeScript(t.Context(), &written))

	assert.NotContains(t, written.String(), itemsType)
	assert.Contains(t, written.String(), notesType)
}

func Test_App_GenerateTypeScript_emptyMigrations(t *testing.T) {
	options := setupPublicItems(t)
	options.Migrations = fstest.MapFS{}
	var written bytes.Buffer

	require.NoError(t, amer.New(options).GenerateTypeScript(t.Context(), &written))

	assert.Contains(t, written.String(), itemsType)
}

func Test_App_GenerateTypeScript_neither(t *testing.T) {
	options := setupNewOptions(t)

	err := amer.New(options).GenerateTypeScript(t.Context(), &bytes.Buffer{})

	assert.ErrorContains(t, err, "migrations may be given instead")
}

func Test_App_GenerateTypeScript_writeMigrations(t *testing.T) {
	options := setupNewOptions(t)
	directory := t.TempDir()
	name := "20260101-000000_keep.sql"
	require.NoError(t, os.WriteFile(filepath.Join(directory, name), []byte(fmt.Sprintf(createTable, "keep")), 0o600))
	options.WriteMigrations = directory
	var written bytes.Buffer

	require.NoError(t, amer.New(options).GenerateTypeScript(t.Context(), &written))

	entries, err := os.ReadDir(directory)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, name, entries[0].Name())
}

const notesType = "    notes: {\n        id: string\n        title: string | null\n    }"
