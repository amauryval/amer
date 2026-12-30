package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const placeBlock = `{"tables":{"items":{"fields":{"place":{"type":"geometry","shape":"point","srid":4326},"data":{"type":"json"}}}}}`

func setupPlaced(tb testing.TB) Instance {
	tb.Helper()
	columns := setupItemsColumns()
	columns["items"] = append(columns["items"], Column{Name: "place", Declared: "TEXT"})
	return setupInstance(tb, columns, placeBlock)
}

func setupSRID(code float64) *float64 {
	return &code
}

func Test_Generate_GeometryProblems(t *testing.T) {
	const located = `"type":"geometry","shape":"point","srid":4326`
	shapes := map[string]any{"values": []Shape{PointShape, LineStringShape, PolygonShape, CollectionShape}}
	cases := []struct {
		name    string
		table   string
		field   string
		indexes string
		want    Problem
	}{
		{name: "no shape", field: `"type":"geometry","srid":4326`, want: Problem{Path: "fields.a.shape", Code: CodeRequired}},
		{name: "an unknown shape", field: `"type":"geometry","shape":"circle","srid":4326`,
			want: Problem{Path: "fields.a.shape", Code: CodeValues, Params: shapes}},
		{name: "no srid", field: `"type":"geometry","shape":"point"`, want: Problem{Path: "fields.a.srid", Code: CodeRequired}},
		{name: "a srid with a fraction", field: `"type":"geometry","shape":"point","srid":1.5`,
			want: Problem{Path: "fields.a.srid", Code: CodeType, Params: map[string]any{"type": "integer"}}},
		{name: "a srid too low", field: `"type":"geometry","shape":"point","srid":0`,
			want: Problem{Path: "fields.a.srid", Code: CodeMin, Params: map[string]any{"min": 1}}},
		{name: "a srid too high", field: `"type":"geometry","shape":"point","srid":1000000`,
			want: Problem{Path: "fields.a.srid", Code: CodeMax, Params: map[string]any{"max": 999999}}},
		{name: "a shape on a text", field: `"type":"text","shape":"point"`,
			want: Problem{Path: "fields.a.shape", Code: CodeUnknown}},
		{name: "a srid on a text", field: `"type":"text","srid":4326`, want: Problem{Path: "fields.a.srid", Code: CodeUnknown}},
		{name: "a pattern", field: located + `,"pattern":"a"`, want: Problem{Path: "fields.a.pattern", Code: CodeUnknown}},
		{name: "a min", field: located + `,"min":1`, want: Problem{Path: "fields.a.min", Code: CodeUnknown}},
		{name: "a max, told as a bound", field: located + `,"max":1`, want: Problem{Path: "fields.a.min", Code: CodeUnknown}},
		{name: "allowed values", field: located + `,"values":["a"]`, want: Problem{Path: "fields.a.values", Code: CodeUnknown}},
		{name: "a table", field: located + `,"table":"parents"`, want: Problem{Path: "fields.a.table", Code: CodeUnknown}},
		{name: "an on_delete", field: located + `,"on_delete":"cascade"`,
			want: Problem{Path: "fields.a.on_delete", Code: CodeUnknown}},
		{name: "an accept", field: located + `,"accept":["image/*"]`, want: Problem{Path: "fields.a.accept", Code: CodeUnknown}},
		{name: "a unique", field: located + `,"unique":true`, want: Problem{Path: "fields.a.unique", Code: CodeUnknown}},
		{name: "a default", field: located + `,"default":{"type":"Point","coordinates":[1,2]}`,
			want: Problem{Path: "fields.a.default", Code: CodeUnknown}},
		{name: "an index naming it", field: located, indexes: `,"indexes":[{"fields":["a","id"],"unique":true}]`,
			want: Problem{Path: "indexes.0", Code: CodeUnknown}},
		{name: "a required one added to a table in place", table: "parents", field: located + `,"required":true`,
			want: Problem{Path: "fields.a.required", Code: CodeRequired}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			table := c.table
			if table == "" {
				table = "places"
			}
			put := setupDefinition(t, `{"fields":[{"name":"a",`+c.field+`}]`+c.indexes+`}`)

			effect, problems, err := Generate(setupInstance(t, setupItemsColumns()), Change{Table: table, Put: put})

			require.NoError(t, err)
			assert.Nil(t, effect)
			assert.Equal(t, []Problem{c.want}, problems)
		})
	}
}

func Test_Generate_GeometryAccepted(t *testing.T) {
	cases := []struct {
		name string
		put  string
	}{
		{name: "a point", put: `{"fields":[{"name":"a","type":"geometry","shape":"point","srid":1}]}`},
		{name: "a required line", put: `{"fields":[{"name":"a","type":"geometry","shape":"linestring","srid":999999,"required":true}]}`},
		{name: "a collection", put: `{"fields":[{"name":"a","type":"geometry","shape":"geometrycollection","srid":4326}]}`},
		{name: "two in one table", put: `{"fields":[{"name":"a","type":"geometry","shape":"polygon","srid":2154},` +
			`{"name":"b","type":"geometry","shape":"point","srid":4326}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			effect, problems, err := Generate(setupInstance(t, setupItemsColumns()),
				Change{Table: "places", Put: setupDefinition(t, c.put)})

			require.NoError(t, err)
			assert.Empty(t, problems)
			assert.NotNil(t, effect)
		})
	}
}

func Test_Generate_GeometryUnsupported(t *testing.T) {
	made := func(field *FieldDefinition) {
		field.Type, field.Table, field.OnDelete, field.Default = Geometry, "", "", nil
		field.Shape, field.SRID = PointShape, setupSRID(4326)
	}
	turned := func(wanted Type, table string) func(*FieldDefinition) {
		return func(field *FieldDefinition) {
			field.Type, field.Table, field.Shape, field.SRID = wanted, table, "", nil
		}
	}
	cases := []struct {
		name  string
		field string
		edit  func(*FieldDefinition)
	}{
		{name: "a text made a geometry", field: "title", edit: made},
		{name: "an integer made a geometry", field: "count", edit: made},
		{name: "a relation made a geometry", field: "parent_id", edit: made},
		{name: "a geometry made a text", field: "place", edit: turned(Text, "")},
		{name: "a geometry made an integer", field: "place", edit: turned(Integer, "")},
		{name: "a geometry made a relation", field: "place", edit: turned(Relation, "parents")},
		{name: "a geometry made a file", field: "place", edit: turned(File, "")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupPlaced(t)

			effect, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", editField(c.field, c.edit))})

			var unsupported *UnsupportedError
			require.ErrorAs(t, err, &unsupported)
			assert.Equal(t, &UnsupportedError{Table: "items", Field: c.field}, unsupported)
			assert.Nil(t, effect)
			assert.Empty(t, problems)
		})
	}
}

func Test_Generate_GeometryChanges(t *testing.T) {
	cases := []struct {
		name           string
		field          string
		edit           func(*FieldDefinition)
		wantStatements bool
		wantLost       []string
		wantChecks     []Check
	}{
		{name: "another srid changes the rules alone", field: "place",
			edit: func(f *FieldDefinition) { f.SRID = setupSRID(2154) }},
		{name: "another shape is checked on the values in place", field: "place",
			edit:       func(f *FieldDefinition) { f.Shape = LineStringShape },
			wantChecks: []Check{{Path: "fields.place", Code: CodeShape, Params: map[string]any{"shape": "linestring"}}}},
		{name: "a structured value made a geometry counts those lost", field: "data",
			edit:           func(f *FieldDefinition) { f.Type, f.Shape, f.SRID = Geometry, PointShape, setupSRID(4326) },
			wantStatements: true, wantLost: []string{"data"}},
		{name: "a geometry made a structured value", field: "place",
			edit:           func(f *FieldDefinition) { f.Type, f.Shape, f.SRID = JSON, "", nil },
			wantStatements: true, wantLost: []string{"place"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupPlaced(t)

			effect, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", editField(c.field, c.edit))})

			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, effect)
			assert.NotNil(t, effect.Block)
			assert.Equal(t, c.wantStatements, len(effect.Statements) > 0)
			assert.ElementsMatch(t, c.wantLost, keysOf(effect.Lost))
			assert.Equal(t, c.wantChecks, setupSaid(effect.Checks))
		})
	}
}

func setupSaid(checks []Check) []Check {
	var said []Check
	for _, check := range checks {
		said = append(said, Check{Path: check.Path, Code: check.Code, Params: check.Params})
	}
	return said
}

func Test_Tightened_Geometry(t *testing.T) {
	cases := []struct {
		name  string
		after string
		want  []Check
	}{
		{name: "nothing changed", after: placeBlock},
		{name: "another srid", after: `{"tables":{"items":{"fields":{"place":{"type":"geometry","shape":"point","srid":2154},"data":{"type":"json"}}}}}`},
		{name: "another shape", after: `{"tables":{"items":{"fields":{"place":{"type":"geometry","shape":"linestring","srid":4326},"data":{"type":"json"}}}}}`,
			want: []Check{{Path: "fields.place", Code: CodeShape, Params: map[string]any{"shape": "linestring"}}}},
		{name: "a structured value declared a geometry",
			after: `{"tables":{"items":{"fields":{"place":{"type":"geometry","shape":"point","srid":4326},"data":{"type":"geometry","shape":"polygon","srid":4326}}}}}`,
			want:  []Check{{Path: "fields.data", Code: CodeShape, Params: map[string]any{"shape": "polygon"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := setupItemsColumns()
			columns["items"] = append(columns["items"], Column{Name: "place", Declared: "TEXT"})

			checks := Tightened(setupPlaced(t).Tables["items"], setupInstance(t, columns, c.after).Tables["items"])

			assert.Equal(t, c.want, setupSaid(checks))
		})
	}
}

func Test_Served_Geometry(t *testing.T) {
	const kept = `{"name":"a","type":"geometry","shape":"point","srid":4326}`
	cases := []struct {
		name   string
		served string
		put    string
		want   *ServedError
	}{
		{name: "another shape of a field served", served: "a",
			put:  `{"fields":[{"name":"a","type":"geometry","shape":"linestring","srid":4326},{"name":"b","type":"text"}]}`,
			want: &ServedError{Table: "items", Field: "a", Versions: []string{"v1"}}},
		{name: "another srid of a field served", served: "a",
			put:  `{"fields":[{"name":"a","type":"geometry","shape":"point","srid":2154},{"name":"b","type":"text"}]}`,
			want: &ServedError{Table: "items", Field: "a", Versions: []string{"v1"}}},
		{name: "a field served kept as it is", served: "a", put: `{"fields":[` + kept + `,{"name":"b","type":"text"}]}`},
		{name: "another srid of a field not served", served: "b",
			put: `{"fields":[{"name":"a","type":"geometry","shape":"point","srid":2154},{"name":"b","type":"text"}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			versions := []Version{{Name: "v1", VersionContent: VersionContent{On: true, Tables: []VersionTable{
				{Name: "items", Table: "items", Fields: []VersionField{{Name: c.served, Field: c.served}}}}}}}
			columns := map[string][]Column{"items": {{Name: "a", Declared: "TEXT"}, {Name: "b", Declared: "TEXT"}}}
			in := setupInstance(t, columns,
				`{"tables":{"items":{"api":true,"fields":{"a":{"type":"geometry","shape":"point","srid":4326}}}}}`)
			in.Versions, in.LastVersion = versions, 1
			put := setupDefinition(t, c.put)
			after := setupSchemaTable("items", true, "b")
			after.add(&Field{Name: "a", Type: Geometry, Shape: put.Fields[0].Shape, SRID: int(*put.Fields[0].SRID)})

			_, _, generated := Generate(in, Change{Table: "items", Put: put})
			checked := CheckServed(&Schema{Tables: map[string]*Table{"items": in.Tables["items"].Table}, Versions: versions},
				&Schema{Tables: map[string]*Table{"items": after}, Versions: versions}, nil)

			for _, err := range []error{generated, checked} {
				if c.want == nil {
					assert.NoError(t, err)
					continue
				}
				var served *ServedError
				require.ErrorAs(t, err, &served)
				assert.Equal(t, c.want, served)
			}
		})
	}
}

func Test_Rules_EncodeGeometry(t *testing.T) {
	encoded, err := setupRules(t, placeBlock).Encode()
	require.NoError(t, err)
	assert.JSONEq(t, `{"functions":{},"tables":{"items":{"fields":{`+
		`"place":{"type":"geometry","shape":"point","srid":4326},"data":{"type":"json"}}}}}`, encoded)

	read, err := DecodeRules([]byte(encoded))
	require.NoError(t, err)
	again, err := read.Encode()
	require.NoError(t, err)
	assert.Equal(t, encoded, again)
}

func Test_Existing_Definition_Geometry(t *testing.T) {
	definition := setupPlaced(t).Tables["items"].Definition()

	field, found := fieldNamed(definition.Fields, "place")

	require.True(t, found)
	assert.Equal(t, FieldDefinition{Name: "place", Type: Geometry, Shape: PointShape, SRID: setupSRID(4326)}, field)
	encoded, err := json.Marshal(field)
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"place","type":"geometry","shape":"point","srid":4326}`, string(encoded))
}

func Test_Generate_GeometryRenamed(t *testing.T) {
	in := setupPlaced(t)
	put := setupEdited(in, "items", editField("place", func(f *FieldDefinition) { f.Name, f.Was = "spot", "place" }))

	effect, problems, err := Generate(in, Change{Table: "items", Put: put})

	require.NoError(t, err)
	require.Empty(t, problems)
	assert.Empty(t, effect.Lost)
	assert.Empty(t, effect.Checks)
	assert.Contains(t, textOf(t, effect), `RENAME COLUMN "place" TO "spot"`)
	assert.Contains(t, textOf(t, effect), `"spot":{"shape":"point","srid":4326,"type":"geometry"}`)
}
