package tablecopy

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

var (
	srid4326 = 4326.0
	srid3857 = 3857.0
	pointA   = json.RawMessage(`{"type":"Point","coordinates":[1,2]}`)
	lineA    = json.RawMessage(`{"type":"LineString","coordinates":[[0,0],[1,1]]}`)
)

func textOf(text string) *string {
	return &text
}

func withoutParams(reasons []Reason) []Reason {
	for i := range reasons {
		reasons[i].Params = nil
	}
	return reasons
}

func Test_Copier_prepare(t *testing.T) {
	cases := []struct {
		name         string
		fields       []Field
		taken        bool
		stale        bool
		tooMany      bool
		wantProblems []schema.Problem
		wantConflict bool
		wantSRID     *float64
	}{
		{
			name:         "no field",
			wantProblems: []schema.Problem{{Path: "fields", Code: schema.CodeRequired}},
		},
		{
			name:         "a column the file does not have",
			fields:       []Field{{Column: "missing", Name: "title", Type: schema.Text}},
			wantProblems: []schema.Problem{{Path: "fields.0.column", Code: schema.CodeUnknown}},
		},
		{
			name:         "a column given twice",
			fields:       []Field{fieldTitle, {Column: "title", Name: "again", Type: schema.Text}},
			wantProblems: []schema.Problem{{Path: "fields.1.column", Code: schema.CodeDuplicate}},
		},
		{
			name:   "a type neither the column's nor text",
			fields: []Field{{Column: "count", Name: "count", Type: schema.Date}},
			wantProblems: []schema.Problem{{Path: "fields.0.type", Code: schema.CodeValues,
				Params: map[string]any{"values": []schema.Type{schema.Integer, schema.Text}}}},
		},
		{
			name:   "a srid other than the file's",
			fields: []Field{{Column: "place", Name: "place", Type: schema.Geometry, Shape: schema.PointShape, SRID: &srid3857}},
			wantProblems: []schema.Problem{{Path: "fields.0.srid", Code: schema.CodeValues,
				Params: map[string]any{"values": []float64{4326}}}},
		},
		{
			name:     "the srid of the file when the request gives none",
			fields:   []Field{fieldPlace},
			wantSRID: &srid4326,
		},
		{
			name:     "the srid of the file when the request repeats it",
			fields:   []Field{{Column: "place", Name: "place", Type: schema.Geometry, Shape: schema.PointShape, SRID: &srid4326}},
			wantSRID: &srid4326,
		},
		{
			name:   "a name not valid",
			fields: []Field{{Column: "title", Name: "1 title", Type: schema.Text}},
			wantProblems: []schema.Problem{{Path: "fields.0.name", Code: schema.CodePattern,
				Params: map[string]any{"pattern": "^[a-z][a-z0-9_]*$"}}},
		},
		{
			name:         "a name given twice, the later one named",
			fields:       []Field{fieldTitle, {Column: "count", Name: "title", Type: schema.Integer}},
			wantProblems: []schema.Problem{{Path: "fields.1.name", Code: schema.CodeDuplicate}},
		},
		{
			name:         "a table name taken",
			fields:       []Field{fieldTitle},
			taken:        true,
			wantProblems: []schema.Problem{{Path: "name", Code: schema.CodeUnique}},
		},
		{
			name:         "more rows than the maximum",
			fields:       []Field{fieldTitle},
			tooMany:      true,
			wantProblems: []schema.Problem{{Path: "rows", Code: schema.CodeMax, Params: map[string]any{"max": maxRows}}},
		},
		{
			name:         "a version behind the schema",
			fields:       []Field{fieldTitle},
			stale:        true,
			wantConflict: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := setupStore(t)
			setupTable(t, st, "other", false)
			files := setupFiles()
			if c.tooMany {
				files.table.Rows = maxRows + 1
			}
			copier, _ := setupCopier(t, st, files, 0)
			req := setupRequest(st, "items", c.fields...)
			if c.taken {
				req.Name = "other"
			}
			if c.stale {
				req.Version = 0
			}
			plan, err := copier.prepare(t.Context(), fileSource, req)
			if c.wantConflict {
				var conflict *store.SchemaConflictError
				require.ErrorAs(t, err, &conflict)
				return
			}
			if c.wantProblems == nil {
				require.NoError(t, err)
				assert.Equal(t, c.wantSRID, plan.change.Put.Fields[0].SRID)
				return
			}
			var invalid *store.InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, c.wantProblems, invalid.Problems)
		})
	}
}

func Test_Copier_Check(t *testing.T) {
	titleRequired := Field{Column: "title", Name: "title", Type: schema.Text, Required: true}
	titleUnique := Field{Column: "title", Name: "title", Type: schema.Text, Unique: true}
	countRequired := Field{Column: "count", Name: "count", Type: schema.Integer, Required: true}
	placeRequired := fieldPlace
	placeRequired.Required = true
	cases := []struct {
		name        string
		fields      []Field
		rows        []map[string]any
		wantRefused int64
		wantReasons []Reason
		wantShapes  map[string]map[schema.Shape]int64
	}{
		{
			name:        "a clean file refuses nothing",
			fields:      []Field{fieldTitle, fieldCount},
			rows:        []map[string]any{{"title": "a", "count": 1}, {"title": "b", "count": 2}},
			wantReasons: []Reason{},
			wantShapes:  map[string]map[schema.Shape]int64{},
		},
		{
			name:        "a row refused for two reasons counts once",
			fields:      []Field{titleRequired, fieldPlace},
			rows:        []map[string]any{{"place": lineA}},
			wantRefused: 1,
			wantReasons: []Reason{
				{Path: "title", Code: schema.CodeRequired, Rows: 1, Examples: []Example{{Row: 1}}},
				{Path: "place", Code: schema.CodeShape, Rows: 1, Examples: []Example{{Row: 1, Value: textOf(string(lineA))}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{"place": {schema.LineStringShape: 1}},
		},
		{
			name:        "reasons by field in the order asked, then by code",
			fields:      []Field{titleRequired, placeRequired},
			rows:        []map[string]any{{"place": lineA}, {"title": "x"}},
			wantRefused: 2,
			wantReasons: []Reason{
				{Path: "title", Code: schema.CodeRequired, Rows: 1, Examples: []Example{{Row: 1}}},
				{Path: "place", Code: schema.CodeRequired, Rows: 1, Examples: []Example{{Row: 2}}},
				{Path: "place", Code: schema.CodeShape, Rows: 1, Examples: []Example{{Row: 1, Value: textOf(string(lineA))}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{"place": {schema.LineStringShape: 1}},
		},
		{
			name:        "three examples at most, from the first row, null when empty",
			fields:      []Field{titleRequired},
			rows:        []map[string]any{{}, {}, {}, {}},
			wantRefused: 4,
			wantReasons: []Reason{
				{Path: "title", Code: schema.CodeRequired, Rows: 4,
					Examples: []Example{{Row: 1}, {Row: 2}, {Row: 3}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{},
		},
		{
			name:        "a text example cut at 200 characters",
			fields:      []Field{titleUnique},
			rows:        []map[string]any{{"title": strings.Repeat("é", 250)}, {"title": strings.Repeat("é", 250)}},
			wantRefused: 1,
			wantReasons: []Reason{
				{Path: "title", Code: schema.CodeUnique, Rows: 1,
					Examples: []Example{{Row: 2, Value: textOf(strings.Repeat("é", 200))}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{},
		},
		{
			name:        "a value given twice in a unique field keeps the first",
			fields:      []Field{titleUnique},
			rows:        []map[string]any{{"title": "a"}, {"title": "b"}, {"title": "a"}, {"title": "a"}},
			wantRefused: 2,
			wantReasons: []Reason{
				{Path: "title", Code: schema.CodeUnique, Rows: 2,
					Examples: []Example{{Row: 3, Value: textOf("a")}, {Row: 4, Value: textOf("a")}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{},
		},
		{
			name:        "a first row refused for another reason takes no value",
			fields:      []Field{titleUnique, countRequired},
			rows:        []map[string]any{{"title": "a"}, {"title": "a", "count": 2}},
			wantRefused: 1,
			wantReasons: []Reason{
				{Path: "count", Code: schema.CodeRequired, Rows: 1, Examples: []Example{{Row: 1}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{},
		},
		{
			name:        "shapes counted by geometry column",
			fields:      []Field{fieldPlace},
			rows:        []map[string]any{{"place": pointA}, {"place": pointA}, {"place": lineA}, {}},
			wantRefused: 1,
			wantReasons: []Reason{
				{Path: "place", Code: schema.CodeShape, Rows: 1, Examples: []Example{{Row: 3, Value: textOf(string(lineA))}}},
			},
			wantShapes: map[string]map[schema.Shape]int64{"place": {schema.PointShape: 2, schema.LineStringShape: 1}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := setupStore(t)
			copier, _ := setupCopier(t, st, setupFiles(c.rows...), 0)
			_, before := st.Current()
			report, err := copier.Check(t.Context(), fileSource, setupRequest(st, "items", c.fields...))
			require.NoError(t, err)
			assert.Equal(t, int64(len(c.rows)), report.Rows)
			assert.Equal(t, c.wantRefused, report.Refused)
			assert.Equal(t, c.wantReasons, withoutParams(report.Reasons))
			assert.Equal(t, c.wantShapes, report.Shapes)
			_, after := st.Current()
			assert.Equal(t, before, after)
			assert.Nil(t, tableOf(st, "items"))
		})
	}
}
