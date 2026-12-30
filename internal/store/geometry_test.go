package store

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const (
	geometryPoint      = `{"type":"Point","coordinates":[2.350,48.85000000000000001]}`
	geometryLine       = `{"type":"LineString","coordinates":[[1,2],[3,4]]}`
	geometryCollection = `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[2.350,48.85]},{"type":"LineString","coordinates":[[1,2],[3,4]]},{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}]}`
)

func setupGeometry(name, shape string, srid int) string {
	return fmt.Sprintf(`{"name":%q,"type":"geometry","shape":%q,"srid":%d}`, name, shape, srid)
}

func setupUpdate(tb testing.TB, s *Store, table, id string, values Record) {
	tb.Helper()
	version := setupGet(tb, s, table, id)[columnVersion].(int64)
	setupWrite(tb, s, func(tx *Tx) error {
		_, err := tx.Update(table, id, version, values)
		return err
	})
}

func setupRefused(t *testing.T, err error, want schema.Problem) {
	t.Helper()
	var invalid *InvalidError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []schema.Problem{want}, invalid.Problems)
}

func Test_Store_Geometry_Literals(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326))
	written := json.RawMessage(geometryPoint)
	moved := json.RawMessage(`{"type":"Point","coordinates":[3.10,47.5]}`)

	created := setupCreate(t, s, "items", Record{"a": written})
	id := created[columnID].(string)

	assert.Equal(t, written, created["a"])
	assert.Equal(t, written, setupGet(t, s, "items", id)["a"])
	setupUpdate(t, s, "items", id, Record{"a": moved})
	assert.Equal(t, moved, setupGet(t, s, "items", id)["a"])
	altitude := json.RawMessage(`{"type":"Point","coordinates":[2.350,48.85,35.50]}`)
	createdAltitude := setupCreate(t, s, "items", Record{"a": altitude})
	assert.Equal(t, altitude, setupGet(t, s, "items", createdAltitude[columnID].(string))["a"])
}

func Test_Store_Geometry_Collection(t *testing.T) {
	cases := []struct {
		name  string
		value string
	}{
		{name: "a mixed collection", value: geometryCollection},
		{name: "an empty collection", value: `{"type":"GeometryCollection","geometries":[]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", fieldTitle, setupGeometry("a", "geometrycollection", 4326))
			created := setupCreate(t, s, "items", Record{"a": json.RawMessage(c.value)})

			assert.Equal(t, json.RawMessage(c.value), created["a"])
			assert.Equal(t, json.RawMessage(c.value), setupGet(t, s, "items", created[columnID].(string))["a"])
		})
	}
}

func Test_Store_Geometry_Refused(t *testing.T) {
	typeProblem := schema.Problem{Path: "a", Code: schema.CodeType, Params: map[string]any{"type": "geometry"}}
	cases := []struct {
		name  string
		value string
		want  schema.Problem
	}{
		{name: "a GeoJSON type unknown", value: `{"type":"Circle","coordinates":[1,2]}`, want: typeProblem},
		{name: "a position of one number", value: `{"type":"Point","coordinates":[1]}`, want: typeProblem},
		{name: "a text", value: `"x"`, want: typeProblem},
		{name: "a collection on a point field", value: geometryCollection,
			want: schema.Problem{Path: "a", Code: schema.CodeShape, Params: map[string]any{"shape": "point"}}},
		{name: "a line on a point field", value: geometryLine,
			want: schema.Problem{Path: "a", Code: schema.CodeShape, Params: map[string]any{"shape": "point"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326))
			id := setupCreatedID(t, s, "items", Record{})

			setupRefused(t, setupCreateError(s, "items", Record{"a": json.RawMessage(c.value)}), c.want)
			setupRefused(t, setupUpdateError(t, s, "items", id, Record{"a": json.RawMessage(c.value)}), c.want)
		})
	}
}

func Test_Store_Geometry_List(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326))
	setupCreate(t, s, "items", Record{"title": "a", "a": json.RawMessage(geometryPoint)})
	setupCreate(t, s, "items", Record{"title": "b"})
	setupCreate(t, s, "items", Record{"title": "c", "a": json.RawMessage(geometryPoint)})
	cases := []struct {
		name  string
		empty string
		want  string
	}{
		{name: "an empty geometry", empty: "true", want: "b"},
		{name: "a geometry in place", empty: "false", want: "ca"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page, err := s.List(context.Background(), "items", rules.Who{Administrator: true},
				url.Values{"filter[a][null]": {c.empty}})
			require.NoError(t, err)
			assert.Equal(t, c.want, setupTitles(page.Items))
		})
	}
}

func Test_Store_Geometry_ShapeChange(t *testing.T) {
	point := json.RawMessage(geometryPoint)
	cases := []struct {
		name string
		rows []Record
		want []schema.Problem
	}{
		{name: "points in place refuse a line", rows: []Record{{"a": point}, {"a": point}},
			want: []schema.Problem{{Path: "fields.a", Code: schema.CodeShape, Params: map[string]any{"records": 2, "shape": "linestring"}}}},
		{name: "no value in place accepts a line", rows: []Record{{"title": "x"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326))
			for _, row := range c.rows {
				setupCreatedID(t, s, "items", row)
			}
			change := setupPut(t, setupVersion(t, s), "items", fieldTitle, setupGeometry("a", "linestring", 4326))

			assert.ElementsMatch(t, c.want, setupPlanned(t, s, change).Problems)
			_, err := s.Change(context.Background(), change)
			if c.want == nil {
				require.NoError(t, err)
				return
			}
			var invalid *InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, c.want, invalid.Problems)
			assert.ErrorIs(t, err, ErrConstraint)
		})
	}
}

func Test_Store_Geometry_SRID(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326))
	id := setupCreatedID(t, s, "items", Record{"a": json.RawMessage(geometryPoint)})
	before := setupGet(t, s, "items", id)

	change := setupPut(t, setupVersion(t, s), "items", fieldTitle, setupGeometry("a", "point", 3857))
	planned := setupPlanned(t, s, change)
	assert.Empty(t, planned.Problems)
	assert.Empty(t, planned.Lost)
	setupChanged(t, s, change)

	after := setupGet(t, s, "items", id)
	assert.Equal(t, before["a"], after["a"])
	assert.Equal(t, before[columnVersion], after[columnVersion])
}

func Test_Store_Geometry_Convert(t *testing.T) {
	point := json.RawMessage(geometryPoint)
	cases := []struct {
		name     string
		from, to string
		before   []any
		wantLost int
		want     []any
	}{
		{name: "json to geometry keeps the values of the shape", from: setupTypedN("json"),
			to:       setupGeometry("n", "point", 4326),
			before:   []any{point, json.RawMessage(geometryLine), json.RawMessage(`"x"`), nil},
			wantLost: 2, want: []any{point, nil, nil, nil}},
		{name: "json to a collection keeps the collections", from: setupTypedN("json"),
			to:       setupGeometry("n", "geometrycollection", 4326),
			before:   []any{json.RawMessage(geometryCollection), point, json.RawMessage(`"x"`), nil},
			wantLost: 2, want: []any{json.RawMessage(geometryCollection), nil, nil, nil}},
		{name: "geometry to json keeps every value", from: setupGeometry("n", "point", 4326), to: setupTypedN("json"),
			before: []any{point}, want: []any{point}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", c.from)
			ids := make([]string, len(c.before))
			for i, value := range c.before {
				ids[i] = setupCreatedID(t, s, "items", Record{"n": value})
			}
			change := setupPut(t, setupVersion(t, s), "items", c.to)

			planned := setupPlanned(t, s, change)
			require.Contains(t, planned.Lost, "n")
			setupChanged(t, s, change)

			assert.Equal(t, c.wantLost, planned.Lost["n"])
			for i, id := range ids {
				assert.Equal(t, c.want[i], setupGet(t, s, "items", id)["n"])
			}
		})
	}
}

func Test_Store_Project_Geometry(t *testing.T) {
	point := json.RawMessage(geometryPoint)
	first := setupTable("items", "a TEXT") + ";\n" + `/* amer {"tables":{"items":{"fields":{"a":{"type":"json"}}}}} */`
	next := `/* amer {"tables":{"items":{"fields":{"a":{"type":"geometry","shape":"point","srid":4326}}}}} */`
	cases := []struct {
		name    string
		values  []json.RawMessage
		wantErr string
	}{
		{name: "a json value no point breaks the geometry", values: []json.RawMessage{point, json.RawMessage(`"x"`)},
			wantErr: `1 records break "shape" of items.a`},
		{name: "json values of the shape pass", values: []json.RawMessage{point, point}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before, after := setupProjectSteps(t.TempDir(), map[string]string{firstFile: first},
				map[string]string{nextFile: next})
			s := setupStore(t, before)
			for _, value := range c.values {
				setupCreate(t, s, "items", Record{"a": value})
			}
			require.NoError(t, s.Close())
			if c.wantErr != "" {
				setupRefusal(t, after, nextFile, c.wantErr)
				return
			}
			assert.Equal(t, 2, setupVersion(t, setupStore(t, after)))
		})
	}
}
