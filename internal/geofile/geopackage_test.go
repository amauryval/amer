package geofile

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Reader_Layers_GeoPackage(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := twoTablesSource(t, contents)
	assert.JSONEq(t, `{"format":"geopackage","layers":[`+
		`{"name":"roads","rows":2,"columns":[{"name":"fid","type":"integer"},{"name":"id","type":"integer"},`+
		`{"name":"name","type":"text"},{"name":"geom","type":"geometry"}],"srid":2154},`+
		`{"name":"notes","rows":1,"columns":[{"name":"id","type":"integer"},{"name":"label","type":"text"}],"srid":null}]}`,
		layersJSON(t, r, src))
}
