package export

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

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
