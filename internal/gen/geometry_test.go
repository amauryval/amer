package gen_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
)

func setupGeometryItems(field *schema.Field) *schema.Schema {
	return setupItems(schema.Table{API: true, Public: &schema.Public{Fields: []string{field.Name}},
		Fields: []*schema.Field{field},
		Roles:  map[string]schema.Right{"editor": schema.RightWrite}})
}

var geoTypeNames = []string{"Point", "MultiPoint", "LineString", "MultiLineString", "Polygon", "MultiPolygon"}

const geoNull = `{"type":"null"}`

var (
	geoPosition   = `{"type":"array","items":{"type":"number"},"minItems":2,"maxItems":3}`
	geoLine       = listOf(geoPosition, 2)
	geoRing       = listOf(geoPosition, 4)
	geoPolygon    = listOf(geoRing, 1)
	geoPoints     = []string{geometryForm("Point", "coordinates", geoPosition), geometryForm("MultiPoint", "coordinates", listOf(geoPosition, 1))}
	geoLines      = []string{geometryForm("LineString", "coordinates", geoLine), geometryForm("MultiLineString", "coordinates", listOf(geoLine, 1))}
	geoPolygons   = []string{geometryForm("Polygon", "coordinates", geoPolygon), geometryForm("MultiPolygon", "coordinates", listOf(geoPolygon, 1))}
	geoAny        = fmt.Sprintf(`{"oneOf":[%s]}`, strings.Join(slices.Concat(geoPoints, geoLines, geoPolygons), ","))
	geoCollection = geometryForm("GeometryCollection", "geometries", `{"type":"array","items":`+geoAny+`}`)
)

func listOf(items string, least int) string {
	return fmt.Sprintf(`{"type":"array","items":%s,"minItems":%d}`, items, least)
}

func geometryForm(name, key, value string) string {
	return fmt.Sprintf(`{"type":"object","properties":{"type":{"type":"string","enum":["%s"]},"%s":%s},`+
		`"required":["type","%s"],"additionalProperties":false}`, name, key, value, key)
}

func oneOf(forms ...string) string {
	return fmt.Sprintf(`{"oneOf":[%s],"x-srid":4326}`, strings.Join(forms, ","))
}

func wordsOf(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
}

func Test_OpenAPI_geometry(t *testing.T) {
	cases := []struct {
		name  string
		field *schema.Field
		want  string
	}{
		{name: "a nullable point", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
			want: oneOf(slices.Concat(geoPoints, []string{geoNull})...)},
		{name: "a required line", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.LineStringShape, SRID: 4326, Required: true},
			want: oneOf(geoLines...)},
		{name: "a nullable polygon", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PolygonShape, SRID: 4326},
			want: oneOf(slices.Concat(geoPolygons, []string{geoNull})...)},
		{name: "a required collection", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.CollectionShape, SRID: 4326, Required: true},
			want: oneOf(geoCollection)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			document := setupDocument(t, setupGeometryItems(c.field), nil)

			got, err := json.Marshal(dig(t, document, "components", "schemas", "record.items", "properties", "g"))
			require.NoError(t, err)
			assert.JSONEq(t, c.want, string(got))
		})
	}
}

func Test_TypeScript_geometry(t *testing.T) {
	cases := []struct {
		name   string
		field  *schema.Field
		member string
		create string
		blocks []string
		absent []string
	}{
		{name: "a nullable point", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
			member: "g: Point | MultiPoint | null", create: "g?: Point | MultiPoint | null",
			blocks: []string{
				"export interface Point {\n    type: 'Point'\n    coordinates: Position\n}",
				"export interface MultiPoint {\n    type: 'MultiPoint'\n    coordinates: Position[]\n}",
			},
			absent: []string{"LineString", "Polygon"}},
		{name: "a required line", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.LineStringShape, SRID: 4326, Required: true},
			member: "g: LineString | MultiLineString", create: "g: LineString | MultiLineString",
			blocks: []string{
				"export interface LineString {\n    type: 'LineString'\n    coordinates: Position[]\n}",
				"export interface MultiLineString {\n    type: 'MultiLineString'\n    coordinates: Position[][]\n}",
			},
			absent: []string{"Point", "Polygon"}},
		{name: "a nullable polygon", field: &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PolygonShape, SRID: 4326},
			member: "g: Polygon | MultiPolygon | null", create: "g?: Polygon | MultiPolygon | null",
			blocks: []string{
				"export interface Polygon {\n    type: 'Polygon'\n    coordinates: Position[][]\n}",
				"export interface MultiPolygon {\n    type: 'MultiPolygon'\n    coordinates: Position[][][]\n}",
			},
			absent: []string{"Point", "LineString"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			written := gen.TypeScript(setupGeometryItems(c.field), gen.Added{})

			assert.Contains(t, string(written), "export type Position = [number, number, number?]\n\n")
			for _, block := range c.blocks {
				assert.Contains(t, string(written), block+"\n\n")
			}
			for _, absent := range c.absent {
				assert.NotContains(t, string(written), absent)
			}
			assertSection(t, written, "export interface Tables ", []string{c.member}, nil)
			assertSection(t, written, "export interface Creates ", []string{c.create}, nil)
			assertSection(t, written, "export interface Filters ", []string{"g: Located"}, nil)
		})
	}
}

func Test_TypeScript_geometryCollection(t *testing.T) {
	written := gen.TypeScript(setupGeometryItems(&schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.CollectionShape, SRID: 4326}), gen.Added{})

	assertSection(t, written, "export interface Tables ", []string{"g: GeometryCollection | null"}, nil)
	assertSection(t, written, "export interface Creates ", []string{"g?: GeometryCollection | null"}, nil)
	block := section(written, "export interface GeometryCollection ")
	assert.Contains(t, block, "type: 'GeometryCollection'")
	assert.Contains(t, block, "geometries: ")
	for _, name := range geoTypeNames {
		assert.Contains(t, wordsOf(block), name)
	}
}

func Test_TypeScript_geometryOnce(t *testing.T) {
	s := setupItems(schema.Table{API: true, Public: &schema.Public{Fields: []string{"g", "c"}},
		Fields: []*schema.Field{
			{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
			{Name: "c", Type: schema.Geometry, Shape: schema.CollectionShape, SRID: 4326},
		},
		Roles: map[string]schema.Right{"editor": schema.RightWrite}})
	written := string(gen.TypeScript(s, gen.Added{}))

	for _, name := range append([]string{"GeometryCollection"}, geoTypeNames...) {
		assert.Equal(t, 1, strings.Count(written, "export interface "+name+" {"), name)
	}
	assert.Equal(t, 1, strings.Count(written, "export type Position = "))
}

func Test_TypeScript_geometryAbsent(t *testing.T) {
	s := setupItems(schema.Table{API: true, Public: &schema.Public{Fields: []string{"title"}},
		Fields: []*schema.Field{{Name: "title", Type: schema.Text}}})

	assert.NotContains(t, string(gen.TypeScript(s, gen.Added{})), "Position")
}

func setupLinked() *schema.Schema {
	return &schema.Schema{Tables: map[string]*schema.Table{
		"items": {Name: "items", API: true, Public: &schema.Public{Fields: []string{"g"}},
			Fields: []*schema.Field{{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326}}},
		"notes": {Name: "notes", API: true, Public: &schema.Public{Fields: []string{"ref"}},
			Fields: []*schema.Field{{Name: "ref", Type: schema.Relation, Target: "items"}}},
		"plain": {Name: "plain", API: true, Public: &schema.Public{Fields: []string{"title"}},
			Fields: []*schema.Field{{Name: "title", Type: schema.Text}}},
	}}
}

func parametersByName(t *testing.T, document map[string]any, path string) map[string]map[string]any {
	t.Helper()
	byName := map[string]map[string]any{}
	for _, parameter := range dig(t, document, "paths", path, "get", "parameters").([]any) {
		byName[dig(t, parameter, "name").(string)] = parameter.(map[string]any)
	}
	return byName
}

func Test_OpenAPI_box(t *testing.T) {
	document := setupDocument(t, setupGeometryItems(&schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326}), nil)

	got, err := json.Marshal(parametersByName(t, document, "/api/table/items")["filter[g][bbox]"])
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"filter[g][bbox]","in":"query","style":"form","explode":false,`+
		`"schema":{"type":"array","items":{"type":"number"},"minItems":4,"maxItems":4}}`, string(got))
}

func Test_OpenAPI_limitMaximum(t *testing.T) {
	cases := []struct {
		name string
		s    *schema.Schema
		want float64
	}{
		{name: "a table with a geometry", s: setupGeometryItems(&schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326}), want: 2000},
		{name: "a table without", s: setupItems(schema.Table{API: true, Public: &schema.Public{Fields: []string{"title"}},
			Fields: []*schema.Field{{Name: "title", Type: schema.Text}}}), want: 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			document := setupDocument(t, c.s, nil)

			assert.Equal(t, c.want, dig(t, parametersByName(t, document, "/api/table/items")["limit"], "schema", "maximum"))
		})
	}
}

func Test_OpenAPI_geometryParam(t *testing.T) {
	cases := []struct {
		name  string
		table string
		want  bool
	}{
		{name: "a table with a geometry", table: "items", want: true},
		{name: "a table relating to one", table: "notes", want: true},
		{name: "a table with neither", table: "plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			document := setupDocument(t, setupLinked(), nil)
			for _, path := range []string{"/api/table/" + c.table, "/api/table/" + c.table + "/{id}"} {
				parameters := parametersByName(t, document, path)
				for _, name := range []string{"geometry", "srid"} {
					_, has := parameters[name]
					assert.Equal(t, c.want, has, path+" "+name)
				}
			}
		})
	}
}

func Test_OpenAPI_readGeometry(t *testing.T) {
	document := setupDocument(t, setupGeometryItems(&schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326}), nil)
	cases := []struct {
		name      string
		component string
		wantText  bool
	}{
		{name: "the read gives GeoJSON or a string", component: "read.items", wantText: true},
		{name: "the record gives GeoJSON alone", component: "record.items"},
		{name: "the creation takes GeoJSON alone", component: "create.items"},
		{name: "the update takes GeoJSON alone", component: "update.items"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			forms := dig(t, document, "components", "schemas", c.component, "properties", "g", "oneOf").([]any)

			hasText := slices.ContainsFunc(forms, func(form any) bool { return dig(t, form, "type") == "string" })
			assert.Equal(t, c.wantText, hasText)
		})
	}
}

func Test_OpenAPI_srid(t *testing.T) {
	document := setupDocument(t, setupGeometryItems(&schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326}), nil)

	for _, path := range []string{"/api/table/items", "/api/table/items/{id}"} {
		got, err := json.Marshal(parametersByName(t, document, path)["srid"])
		require.NoError(t, err)
		assert.JSONEq(t, `{"name":"srid","in":"query","schema":{"type":"integer","minimum":1,"maximum":999999}}`, string(got))
	}
}
