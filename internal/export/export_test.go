package export

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const pointGeoJSON = `{"type":"Point","coordinates":[2.5,48.5]}`

func setupColumn(name string, typ schema.Type, srid int) rules.ExportColumn {
	return rules.ExportColumn{Name: name, Field: &schema.Field{Name: name, Type: typ, SRID: srid}}
}

func setupQuery(srid int, columns ...rules.ExportColumn) *rules.ExportQuery {
	query := &rules.ExportQuery{Columns: columns, SRID: srid}
	for _, column := range columns {
		if column.Field.Type == schema.Geometry {
			query.Geometries = append(query.Geometries, column)
		}
	}
	return query
}

func setupRows(records ...[]any) Rows {
	return func(_ context.Context, _ []rules.ExportColumn, visit func([]any) error) error {
		for _, record := range records {
			if err := visit(record); err != nil {
				return err
			}
		}
		return nil
	}
}

func setupConvert() (Convert, *[]*schema.Projection) {
	var calls []*schema.Projection
	convert := func(_ context.Context, to *schema.Projection) error {
		calls = append(calls, to)
		return nil
	}
	return convert, &calls
}

func setupSheet(t *testing.T, format Format, query *rules.ExportQuery, geometry string, convert Convert) *Sheet {
	t.Helper()
	sheet, problems := NewSheet(format, query, geometry, convert)
	require.Empty(t, problems)
	return sheet
}

func writeCSV(t *testing.T, sheet *Sheet, rows Rows, asked CSVOptions) string {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, sheet.WriteCSV(t.Context(), &out, rows, asked))
	return out.String()
}

func writeGeoJSON(t *testing.T, sheet *Sheet, rows Rows) string {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, sheet.WriteGeoJSON(t.Context(), &out, rows))
	return out.String()
}

func Test_WriteCSV(t *testing.T) {
	cases := []struct {
		name    string
		columns []rules.ExportColumn
		records [][]any
		asked   CSVOptions
		want    string
	}{
		{
			name: "mark, header and values",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("n", schema.Integer, 0),
				setupColumn("d", schema.Decimal, 0), setupColumn("b", schema.Boolean, 0)},
			records: [][]any{{"x", int64(3), 1.5, true}},
			want:    "\ufeffa,n,d,b\nx,3,1.5,true\n",
		},
		{
			name:    "a geometry in WKT",
			columns: []rules.ExportColumn{setupColumn("geom", schema.Geometry, 4326)},
			records: [][]any{{pointGeoJSON}},
			want:    "\ufeffgeom\nPOINT (2.5 48.5)\n",
		},
		{
			name:    "a json and a list as JSON",
			columns: []rules.ExportColumn{setupColumn("j", schema.JSON, 0), setupColumn("l", schema.Files, 0)},
			records: [][]any{{`{"k":"v"}`, `["x","y"]`}},
			want:    "\ufeffj,l\n" + `"{""k"":""v""}","[""x"",""y""]"` + "\n",
		},
		{
			name:    "null as an empty cell",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("n", schema.Integer, 0)},
			records: [][]any{{nil, int64(2)}, {"x", nil}},
			want:    "\ufeffa,n\n,2\nx,\n",
		},
		{
			name:    "a formula is escaped",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0)},
			records: [][]any{{"=1+1"}, {"+x"}, {"-x"}, {"@x"}, {"\tx"}, {"\rx"}},
			want:    "\ufeffa\n'=1+1\n'+x\n'-x\n'@x\n'\tx\n\"'\rx\"\n",
		},
		{
			name:    "a formula is kept when raw",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0)},
			records: [][]any{{"=1+1"}, {"+x"}, {"-x"}, {"@x"}, {"\tx"}, {"\rx"}},
			asked:   CSVOptions{Raw: true},
			want:    "\ufeffa\n=1+1\n+x\n-x\n@x\n\"\tx\"\n\"\rx\"\n",
		},
		{
			name:    "a negative number is not escaped",
			columns: []rules.ExportColumn{setupColumn("d", schema.Decimal, 0), setupColumn("n", schema.Integer, 0)},
			records: [][]any{{-1.5, int64(-1)}},
			want:    "\ufeffd,n\n-1.5,-1\n",
		},
		{
			name:    "semicolon separates and writes decimals with a comma",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("n", schema.Integer, 0), setupColumn("d", schema.Decimal, 0)},
			records: [][]any{{"x", int64(3), 2.5}},
			asked:   CSVOptions{Semicolon: true},
			want:    "\ufeffa;n;d\nx;3;2,5\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sheet := setupSheet(t, CSV, setupQuery(0, c.columns...), "", nil)
			assert.Equal(t, c.want, writeCSV(t, sheet, setupRows(c.records...), c.asked))
		})
	}
}

func Test_WriteGeoJSON(t *testing.T) {
	cases := []struct {
		name    string
		columns []rules.ExportColumn
		srid    int
		records [][]any
		want    string
	}{
		{
			name:    "a FeatureCollection in WGS 84 without crs",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("geom", schema.Geometry, 4326)},
			records: [][]any{{"x", pointGeoJSON}},
			want: `{"type":"FeatureCollection","features":[{"type":"Feature",` +
				`"geometry":{"type":"Point","coordinates":[2.5,48.5]},"properties":{"a":"x"}}]}`,
		},
		{
			name:    "another projection named by crs",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("geom", schema.Geometry, 2154)},
			srid:    2154,
			records: [][]any{{"x", pointGeoJSON}},
			want: `{"type":"FeatureCollection","crs":{"type":"name","properties":{"name":"urn:ogc:def:crs:EPSG::2154"}},` +
				`"features":[{"type":"Feature","geometry":{"type":"Point","coordinates":[2.5,48.5]},` +
				`"properties":{"a":"x"}}]}`,
		},
		{
			name:    "a record without geometry",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("geom", schema.Geometry, 4326)},
			records: [][]any{{"x", nil}},
			want:    `{"type":"FeatureCollection","features":[{"type":"Feature","geometry":null,"properties":{"a":"x"}}]}`,
		},
		{
			name:    "no record",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("geom", schema.Geometry, 4326)},
			want:    `{"type":"FeatureCollection","features":[]}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			convert, _ := setupConvert()
			sheet := setupSheet(t, GeoJSON, setupQuery(c.srid, c.columns...), "", convert)
			assert.JSONEq(t, c.want, writeGeoJSON(t, sheet, setupRows(c.records...)))
		})
	}
}

func Test_NewSheet(t *testing.T) {
	text := setupColumn("a", schema.Text, 0)
	geom := setupColumn("geom", schema.Geometry, 4326)
	other := setupColumn("other", schema.Geometry, 2154)
	cases := []struct {
		name     string
		format   Format
		columns  []rules.ExportColumn
		geometry string
		wantPath string
		wantCode string
	}{
		{name: "GeoJSON without a geometry field", format: GeoJSON, columns: []rules.ExportColumn{text},
			wantPath: "format", wantCode: schema.CodeValues},
		{name: "several geometries and none named", format: GeoJSON, columns: []rules.ExportColumn{geom, other},
			wantPath: "geometry", wantCode: schema.CodeRequired},
		{name: "an unknown geometry", format: GeoJSON, columns: []rules.ExportColumn{geom, other}, geometry: "missing",
			wantPath: "geometry", wantCode: schema.CodeUnknown},
		{name: "one geometry, none named", format: GeoJSON, columns: []rules.ExportColumn{text, geom}},
		{name: "a named geometry", format: GeoJSON, columns: []rules.ExportColumn{geom, other}, geometry: "other"},
		{name: "CSV needs no geometry", format: CSV, columns: []rules.ExportColumn{text}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sheet, problems := NewSheet(c.format, setupQuery(0, c.columns...), c.geometry, nil)
			if c.wantCode == "" {
				assert.Empty(t, problems)
				assert.NotNil(t, sheet)
				return
			}
			assert.Nil(t, sheet)
			require.Len(t, problems, 1)
			assert.Equal(t, c.wantPath, problems[0].Path)
			assert.Equal(t, c.wantCode, problems[0].Code)
		})
	}
}

func Test_Sheet_Check(t *testing.T) {
	cases := []struct {
		name      string
		format    Format
		srid      int
		column    int
		wantCalls int
		wantSRID  int
	}{
		{name: "the asked projection differs from the column's", format: CSV, srid: 4326, column: 2154,
			wantCalls: 1, wantSRID: 4326},
		{name: "the asked projection is the column's", format: CSV, srid: 2154, column: 2154},
		{name: "no projection asked", format: CSV, column: 2154},
		{name: "a GeoJSON is converted to WGS 84 by default", format: GeoJSON, column: 2154,
			wantCalls: 1, wantSRID: 4326},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			convert, calls := setupConvert()
			query := setupQuery(c.srid, setupColumn("a", schema.Text, 0), setupColumn("geom", schema.Geometry, c.column))
			sheet := setupSheet(t, c.format, query, "", convert)
			require.NoError(t, sheet.Check(t.Context()))
			require.Len(t, *calls, c.wantCalls)
			if c.wantCalls > 0 {
				assert.Equal(t, c.wantSRID, (*calls)[0].SRID)
				assert.Len(t, (*calls)[0].Geometries, 1)
			}
		})
	}
}
