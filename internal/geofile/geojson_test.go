package geofile

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Reader_Layers_GeoJSON(t *testing.T) {
	cases := []struct {
		name     string
		crs      string
		features string
		want     string
	}{
		{name: "a property seen as integer then decimal is decimal", features: oneN + `,` +
			`{"type":"Feature","properties":{"n":2.5},"geometry":null}`,
			want: `{"format":"geojson","layers":[{"name":"features","rows":2,"columns":[{"name":"n","type":"decimal"},` +
				`{"name":"geometry","type":"geometry"}],"srid":4326}]}`},
		{name: "a crs named by EPSG code", crs: epsgCRS, features: oneN,
			want: `{"format":"geojson","layers":[{"name":"features","rows":1,"columns":[{"name":"n","type":"integer"},` +
				`{"name":"geometry","type":"geometry"}],"srid":2154}]}`},
		{name: "a property named geom", features: `{"type":"Feature","properties":{"geom":"g","geometry":1},"geometry":null}`,
			want: `{"format":"geojson","layers":[{"name":"features","rows":1,"columns":[{"name":"geom","type":"text"},` +
				`{"name":"geometry","type":"integer"},{"name":"geometry_2","type":"geometry"}],"srid":4326}]}`},
		{name: "a height leaves WGS 84", features: `{"type":"Feature","properties":{"n":1},` +
			`"geometry":{"type":"Point","coordinates":[1,2,3]}}`,
			want: `{"format":"geojson","layers":[{"name":"features","rows":1,"columns":[{"name":"n","type":"integer"},` +
				`{"name":"geometry","type":"geometry"}],"srid":4326}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, "roads.geojson", []byte(setupGeoJSON(c.crs, c.features)))
			assert.JSONEq(t, c.want, layersJSON(t, r, src))
		})
	}
}

func Test_Reader_Stream_GeoJSON(t *testing.T) {
	cases := []struct {
		name     string
		features string
		want     [][]any
	}{
		{name: "an integer beyond 2^53 keeps its digits",
			features: `{"type":"Feature","properties":{"n":9007199254740993},"geometry":` + pointA + `}`,
			want:     [][]any{{int64(9007199254740993), json.RawMessage(pointA)}}},
		{name: "a moment keeps its offset",
			features: `{"type":"Feature","properties":{"n":"2024-01-02T03:04:05+02:00"},"geometry":null}`,
			want:     [][]any{{"2024-01-02T01:04:05.000Z", nil}}},
		{name: "a day and a list",
			features: `{"type":"Feature","properties":{"d":"2024-01-02","l":["x","y"]},"geometry":null}`,
			want:     [][]any{{"2024-01-02", json.RawMessage(`["x","y"]`), nil}}},
		{name: "a property named geom",
			features: `{"type":"Feature","properties":{"geom":"g"},"geometry":` + pointA + `}`,
			want:     [][]any{{"g", json.RawMessage(pointA)}}},
		{name: "a null geometry is nil", features: oneN, want: [][]any{{int64(1), nil}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, "roads.geojson", []byte(setupGeoJSON("", c.features)))
			_, rows := streamOf(t, r, src, setupWanted(t, r, src))
			assert.Equal(t, c.want, rows)
		})
	}
}

func Test_Reader_Layers_GeoJSON_TooLarge(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupFile(t, contents, "roads.geojson", []byte(roadsGeoJSON))
	path, err := contents.Path(src.Content)
	require.NoError(t, err)
	require.NoError(t, os.Truncate(path, maxGeoJSON+1))
	_, err = r.Layers(t.Context(), src)
	assert.Equal(t, []schema.Problem{{Path: "size", Code: schema.CodeMax, Params: map[string]any{"max": int64(maxGeoJSON)}}},
		problemsOf(t, err))
}
