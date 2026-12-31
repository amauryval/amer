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
