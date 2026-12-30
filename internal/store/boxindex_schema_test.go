package store

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

const (
	boxFieldsTitleA = `"title":{"type":"text"},"a":{"type":"geometry","shape":"point","srid":4326}`
	boxFieldsB      = `,"b":{"type":"geometry","shape":"linestring","srid":4326}`
)

func setupBoxFields(table, fields string) string {
	return fmt.Sprintf(`/* amer {"tables":{%q:{"fields":{%s}}}} */`, table, fields)
}

func setupBoxRename(from, to string) string {
	return fmt.Sprintf(`/* amer {"rename":{"from":%q,"to":%q}} */`, from, to)
}

func setupBoxRow(table, verb, id, title, point string) string {
	return fmt.Sprintf(`%s INTO %s (id, created_at, updated_at, _version, title, a) VALUES ('%s', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 1, '%s', '%s')`,
		verb, quote(table), id, title, point)
}

func setupBoxFirst(table string) string {
	return setupTable(quote(table), "title TEXT", "a TEXT", "b TEXT") + ";\n" + setupBoxRow(table, "INSERT", "r1", "p", boxPoint) +
		";\n" + setupBoxFields(table, boxFieldsTitleA+boxFieldsB)
}

func setupBoxMigration(tb testing.TB, first, next string) *Store {
	tb.Helper()
	before, after := setupProjectSteps(tb.TempDir(), map[string]string{firstFile: first},
		map[string]string{nextFile: next})
	require.NoError(tb, setupStore(tb, before).Close())
	return setupStore(tb, after)
}

func setupBoxIndexCount(tb testing.TB, s *Store, table, field string) int {
	tb.Helper()
	return setupCount(tb, s, "SELECT count(*) FROM sqlite_schema WHERE name = '"+schema.BoxTable(table, field)+"'")
}

func setupBoxPoint(tb testing.TB) *Store {
	tb.Helper()
	s := setupBoxTable(tb, fieldTitle, setupGeometry("a", "point", 4326))
	setupCreate(tb, s, "items", Record{"title": "p", "a": json.RawMessage(boxPoint)})
	return s
}

func setupRenamedGeometry(name, was string) string {
	return fmt.Sprintf(`{"name":%q,"was":%q,"type":"geometry","shape":"point","srid":4326}`, name, was)
}

func Test_Store_BoxIndex_Migration(t *testing.T) {
	cases := []struct {
		name    string
		next    string
		wantOld string
		wantNew string
	}{
		{name: "an insert", next: setupBoxRow("items", "INSERT", "r2", "q", boxPoint), wantOld: "qp", wantNew: ""},
		{name: "an update of a geometry", next: `UPDATE items SET a = '` + boxFar + `' WHERE id = 'r1'`, wantOld: "", wantNew: "p"},
		{name: "an insert or replace of a row by its id", next: setupBoxRow("items", "INSERT OR REPLACE", "r1", "p", boxFar), wantOld: "", wantNew: "p"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxMigration(t, setupBoxFirst("items"), c.next)
			assert.Equal(t, c.wantOld, setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
			assert.Equal(t, c.wantNew, setupBoxTitles(t, s, "items", "filter[a][bbox]=49,49,51,51"))
		})
	}
}

func Test_Store_BoxIndex_MigrationDrop(t *testing.T) {
	s := setupBoxMigration(t, setupBoxFirst("items"), `UPDATE items SET a = '`+boxFar+`' WHERE id = 'r1';`+"\n"+
		`ALTER TABLE items DROP COLUMN b;`+"\n"+setupBoxFields("items", boxFieldsTitleA))
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[a][bbox]=49,49,51,51"))
	assert.Equal(t, 0, setupBoxIndexCount(t, s, "items", "b"))
}

func Test_Store_BoxIndex_MigrationRename(t *testing.T) {
	cases := []struct {
		name     string
		from, to string
	}{
		{name: "a rename", from: "items", to: "others"},
		{name: "a rename of the case only", from: "Items", to: "items"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxMigration(t, setupBoxFirst(c.from), setupBoxRename(c.from, c.to))
			assert.Equal(t, "p", setupBoxTitles(t, s, c.to, "filter[a][bbox]=0,0,2,2"))
		})
	}
}

func Test_Store_BoxIndex_RenamedWrites(t *testing.T) {
	s := setupBoxMigration(t, setupBoxFirst("items"), setupBoxRename("items", "others"))
	created := setupCreatedID(t, s, "others", Record{"title": "q", "a": json.RawMessage(boxPoint)})
	assert.Equal(t, "pq", setupBoxTitles(t, s, "others", "filter[a][bbox]=0,0,2,2&sort=title"))
	setupUpdate(t, s, "others", created, Record{"a": json.RawMessage(boxFar)})
	assert.Equal(t, "p", setupBoxTitles(t, s, "others", "filter[a][bbox]=0,0,2,2&sort=title"))
}

func Test_Store_BoxIndex_OddNames(t *testing.T) {
	cases := []struct {
		name  string
		table string
	}{
		{name: "a dot in the name", table: "a.b"},
		{name: "a quote in the name", table: `it"s`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxMigration(t, setupBoxFirst(c.table), setupBoxRow(c.table, "INSERT", "r2", "q", boxPoint))
			assert.Equal(t, "qp", setupBoxTitles(t, s, c.table, "filter[a][bbox]=0,0,2,2"))
			assert.Equal(t, 1, setupBoxIndexCount(t, s, c.table, "a"))
			setupApply(t, s, "others", fieldTitle)
			assert.Equal(t, "qp", setupBoxTitles(t, s, c.table, "filter[a][bbox]=0,0,2,2"))
		})
	}
}

func Test_Store_BoxIndex_AddField(t *testing.T) {
	s := setupBoxTable(t, fieldTitle)
	setupCreate(t, s, "items", Record{"title": "p"})
	setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326))
	assert.Equal(t, "", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
	setupCreate(t, s, "items", Record{"title": "q", "a": json.RawMessage(boxPoint)})
	assert.Equal(t, "q", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
}

func Test_Store_BoxIndex_RenameField(t *testing.T) {
	s := setupBoxPoint(t)
	setupChanged(t, s, setupPut(t, setupVersion(t, s), "items", fieldTitle, setupRenamedGeometry("b", "a")))
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[b][bbox]=0,0,2,2"))
}

func Test_Store_BoxIndex_SwapFields(t *testing.T) {
	s := setupBoxTable(t, fieldTitle, setupGeometry("a", "point", 4326), setupGeometry("b", "point", 4326))
	setupCreate(t, s, "items", Record{"title": "p", "a": json.RawMessage(boxPoint), "b": json.RawMessage(boxFar)})
	setupChanged(t, s, setupPut(t, setupVersion(t, s), "items", fieldTitle,
		setupRenamedGeometry("a", "b"), setupRenamedGeometry("b", "a")))
	assert.Equal(t, "", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[a][bbox]=49,49,51,51"))
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[b][bbox]=0,0,2,2"))
}

func Test_Store_BoxIndex_DropField(t *testing.T) {
	s := setupBoxPoint(t)
	require.Equal(t, 1, setupBoxIndexCount(t, s, "items", "a"))
	setupApply(t, s, "items", fieldTitle)
	assert.Equal(t, 0, setupBoxIndexCount(t, s, "items", "a"))
}

func Test_Store_BoxIndex_Rebuild(t *testing.T) {
	s := setupBoxPoint(t)
	setupApply(t, s, "items", `{"name":"title","type":"text","required":true}`, setupGeometry("a", "point", 4326))
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
}

func Test_Store_BoxIndex_OtherTable(t *testing.T) {
	s := setupBoxPoint(t)
	setupApply(t, s, "others", fieldTitle)
	query := "SELECT rowid FROM sqlite_schema WHERE name = '" + schema.BoxTable("items", "a") + "'"
	before := setupCount(t, s, query)
	setupApply(t, s, "others", fieldTitle, `{"name":"n","type":"integer"}`)
	assert.Equal(t, before, setupCount(t, s, query))
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
}

func Test_Store_BoxIndex_TypeChange(t *testing.T) {
	cases := []struct {
		name      string
		from, to  string
		wantIndex int
	}{
		{name: "a geometry turned to json loses its index", from: setupGeometry("n", "point", 4326),
			to: setupTypedN("json"), wantIndex: 0},
		{name: "a json turned to geometry is indexed", from: setupTypedN("json"),
			to: setupGeometry("n", "point", 4326), wantIndex: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", fieldTitle, c.from)
			setupCreate(t, s, "items", Record{"title": "p", "n": json.RawMessage(boxPoint)})
			setupChanged(t, s, setupPut(t, setupVersion(t, s), "items", fieldTitle, c.to))
			assert.Equal(t, c.wantIndex, setupBoxIndexCount(t, s, "items", "n"))
			if c.wantIndex == 1 {
				assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[n][bbox]=0,0,2,2"))
			}
		})
	}
}

func Test_Store_BoxIndex_DropTable(t *testing.T) {
	s := setupBoxPoint(t)
	require.Equal(t, 1, setupBoxIndexCount(t, s, "items", "a"))
	setupChanged(t, s, setupDrop(setupVersion(t, s), "items"))
	assert.Equal(t, 0, setupBoxIndexCount(t, s, "items", "a"))
}
