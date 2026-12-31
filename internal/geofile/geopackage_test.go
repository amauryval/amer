package geofile

import (
	"encoding/json"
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

func Test_Reader_Layers_GeoPackage_Types(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupFile(t, contents, "roads.gpkg", setupPackage(t, typedRows))
	assert.JSONEq(t, `{"format":"geopackage","layers":[{"name":"roads","rows":2,"columns":[`+
		`{"name":"fid","type":"integer"},{"name":"id","type":"integer"},{"name":"flag","type":"boolean"},`+
		`{"name":"amount","type":"decimal"},{"name":"day","type":"date"},{"name":"moment","type":"instant"},`+
		`{"name":"geom","type":"geometry"}],"srid":2154}]}`, layersJSON(t, r, src))
}

func Test_Reader_Stream_GeoPackage_Types(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupFile(t, contents, "roads.gpkg", setupPackage(t, typedRows))
	_, rows := streamOf(t, r, src, setupWanted(t, r, src))
	assert.Equal(t, [][]any{
		{int64(1), int64(1), true, 1.5, "2024-01-02", "2024-01-02T03:04:05.000Z", json.RawMessage(pointA)},
		{int64(2), int64(2), nil, nil, nil, nil, nil},
	}, rows)
}
