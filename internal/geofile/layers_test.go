package geofile

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Reader_Layers(t *testing.T) {
	cases := []struct {
		name   string
		source sourceMaker
		want   string
	}{
		{name: "geojson", source: geoJSONSource, want: `{"format":"geojson","layers":[{"name":"features","rows":2,` +
			`"columns":[{"name":"name","type":"text"},{"name":"n","type":"integer"},{"name":"geometry","type":"geometry"}],` +
			`"srid":4326}]}`},
		{name: "kml", source: kmlSource, want: `{"format":"kml","layers":[{"name":"roads","rows":2,` +
			`"columns":[{"name":"name","type":"text"},{"name":"description","type":"text"},{"name":"geometry","type":"geometry"}],` +
			`"srid":4326}]}`},
		{name: "geopackage", source: geoPackageSource, want: `{"format":"geopackage","layers":[{"name":"roads","rows":2,` +
			`"columns":[{"name":"fid","type":"integer"},{"name":"id","type":"integer"},{"name":"name","type":"text"},` +
			`{"name":"geom","type":"geometry"}],"srid":2154}]}`},
		{name: "shapefile", source: shapefileSource, want: `{"format":"shapefile","layers":[{"name":"roads","rows":2,` +
			`"columns":[{"name":"id","type":"integer"},{"name":"name","type":"text"},{"name":"geometry","type":"geometry"}],` +
			`"srid":2154}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			assert.JSONEq(t, c.want, layersJSON(t, r, src))
		})
	}
}
