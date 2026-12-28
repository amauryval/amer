package store

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Store_Schema_componentAdminRole(t *testing.T) {
	var logs bytes.Buffer
	options := setupOptions(t.TempDir(), setupComponent("lib", setupTable("lib_items", "title TEXT"),
		`/* amer {"tables":{"lib_items":{"roles":{"admin":"read"}}}} */`))
	options.AdminRole = "admin"
	options.Logger = slog.New(slog.NewTextHandler(&logs, nil))

	setupStore(t, options)

	assert.Contains(t, logs.String(), "A table names the administrator's role")
	assert.Contains(t, logs.String(), "table=lib_items")
}

func Test_Store_Schema_componentAdminRoleFunction(t *testing.T) {
	var logs bytes.Buffer
	options := setupOptions(t.TempDir(), setupComponent("lib", setupTable("lib_items", "title TEXT"),
		`/* amer {"functions":{"f":{"roles":["admin"]}}} */`))
	options.AdminRole = "admin"
	options.Logger = slog.New(slog.NewTextHandler(&logs, nil))

	setupStore(t, options)

	assert.Contains(t, logs.String(), "A function names the administrator's role")
	assert.Contains(t, logs.String(), "function=f")
}

func Test_Store_Schema_componentRoles(t *testing.T) {
	dir := t.TempDir()
	series := []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"))}
	first := setupStore(t, setupOptions(dir, series...))
	version := setupVersion(t, first)
	setupChanged(t, first, setupPutJSON(t, version, "lib_items",
		`{"fields":[{"name":"title","type":"text"}],"roles":{"editor":"write"},"realtime":true}`))
	assert.NoError(t, first.Close())

	second := setupStore(t, setupOptions(dir, series...))
	table := setupSchema(second).Tables["lib_items"]

	assert.Equal(t, map[string]schema.Right{"editor": schema.RightWrite}, table.Roles)
	assert.True(t, table.Realtime)
}

func Test_Store_Schema_componentRolesOverride(t *testing.T) {
	dir := t.TempDir()
	series := []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"),
		`/* amer {"tables":{"lib_items":{"roles":{"editor":"read"}}}} */`)}
	first := setupStore(t, setupOptions(dir, series...))
	version := setupVersion(t, first)
	setupChanged(t, first, setupPutJSON(t, version, "lib_items",
		`{"fields":[{"name":"title","type":"text"}],"roles":{"editor":"write"}}`))
	assert.NoError(t, first.Close())

	second := setupStore(t, setupOptions(dir, series...))

	assert.Equal(t, map[string]schema.Right{"editor": schema.RightWrite}, setupSchema(second).Tables["lib_items"].Roles)
}

func Test_Store_Schema_componentBadRight(t *testing.T) {
	series := []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"),
		`/* amer {"tables":{"lib_items":{"roles":{"editor":"own"}}}} */`)}

	s, err := Open(t.Context(), setupOptions(t.TempDir(), series...))

	assert.Nil(t, s)
	assert.ErrorContains(t, err, "roles.editor")
}
