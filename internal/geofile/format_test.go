package geofile

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
)

func Test_Reader_Layers_Refused(t *testing.T) {
	cut := setupShapeParts(t, roadsRows)
	cut[".shp"] = cut[".shp"][:120]
	cases := []struct {
		name       string
		file       string
		content    []byte
		wantReason string
	}{
		{name: "a text", file: "notes.txt", content: []byte("just some text"), wantReason: datafile.ReasonFormat},
		{name: "a zip without a .shp", file: "roads.zip", content: setupZip(t, map[string][]byte{"readme.txt": []byte("x")}),
			wantReason: datafile.ReasonFormat},
		{name: "an XML that is no KML", file: "roads.kml", content: []byte(`<?xml version="1.0"?><root><a/></root>`),
			wantReason: datafile.ReasonFormat},
		{name: "a VRT", file: "roads.vrt",
			content:    []byte(`<OGRVRTDataSource><OGRVRTLayer name="roads"/></OGRVRTDataSource>`),
			wantReason: datafile.ReasonFormat},
		{name: "a plain SQLite database", file: "roads.db", content: setupSQLite(t), wantReason: datafile.ReasonFormat},
		{name: "a GeoJSON cut short", file: "roads.geojson", content: []byte(roadsGeoJSON[:60]),
			wantReason: datafile.ReasonContent},
		{name: "a GeoJSON whose crs is a link", file: "roads.geojson", content: []byte(setupGeoJSON(linkCRS, oneN)),
			wantReason: datafile.ReasonFormat},
		{name: "a GeoJSON whose crs is an address", file: "roads.geojson", content: []byte(setupGeoJSON(urlCRS, oneN)),
			wantReason: datafile.ReasonFormat},
		{name: "a GeoJSON whose geometry has a crs that is a link", file: "roads.geojson",
			content:    []byte(`{"type":"Point","coordinates":[1,2],"crs":` + linkCRS + `}`),
			wantReason: datafile.ReasonFormat},
		{name: "a GeoJSON with an integer of more than 64 bits", file: "roads.geojson",
			content:    []byte(`{"type":"Feature","properties":{"n":123456789012345678901},"geometry":null}`),
			wantReason: datafile.ReasonContent},
		{name: "a Shapefile cut short in its zip", file: "roads.zip",
			content: setupZip(t, shapeEntries("roads", cut, strings.ToLower)), wantReason: datafile.ReasonContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, c.file, c.content)
			_, err := r.Layers(t.Context(), src)
			failed := failureOf(t, err)
			assert.Equal(t, datafile.CodeUnreadable, failed.Code)
			assert.Equal(t, map[string]any{"reason": c.wantReason}, failed.Params)
			requireWorkEmpty(t, contents)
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
