package geofile

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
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

func Test_Reader_Stream(t *testing.T) {
	cases := []struct {
		name   string
		source sourceMaker
		want   [][]any
	}{
		{name: "geojson", source: geoJSONSource, want: [][]any{
			{"a", int64(1), json.RawMessage(pointA)}, {"b", int64(2), json.RawMessage(pointB)}}},
		{name: "kml", source: kmlSource, want: [][]any{
			{"a", "first", json.RawMessage(pointA)}, {"b", "second", json.RawMessage(pointB)}}},
		{name: "geopackage", source: geoPackageSource, want: [][]any{
			{int64(1), int64(1), "café", json.RawMessage(pointA)}, {int64(2), int64(2), "b", json.RawMessage(pointB)}}},
		{name: "shapefile", source: shapefileSource, want: [][]any{
			{int64(1), "café", json.RawMessage(pointA)}, {int64(2), "b", json.RawMessage(pointB)}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			ranks, rows := streamOf(t, r, src, setupWanted(t, r, src))
			assert.Equal(t, []int64{1, 2}, ranks)
			assert.Equal(t, c.want, rows)
		})
	}
}

func Test_Reader_Columns_Layer(t *testing.T) {
	cases := []struct {
		name         string
		source       sourceMaker
		layer        string
		wantProblems []schema.Problem
	}{
		{name: "several layers, none asked", source: twoTablesSource,
			wantProblems: []schema.Problem{{Path: "layer", Code: schema.CodeRequired}}},
		{name: "an unknown layer", source: twoTablesSource, layer: "zz",
			wantProblems: []schema.Problem{{Path: "layer", Code: schema.CodeUnknown}}},
		{name: "one layer, none asked", source: geoJSONSource},
		{name: "a CSV with a layer", source: csvSource, layer: "roads",
			wantProblems: []schema.Problem{{Path: "layer", Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			src.Layer = c.layer
			_, err := r.Columns(t.Context(), src, nil)
			if len(c.wantProblems) == 0 {
				require.NoError(t, err)
				return
			}
			assert.Equal(t, c.wantProblems, problemsOf(t, err))
		})
	}
}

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

func Test_Reader_Stream_AsText(t *testing.T) {
	cases := []struct {
		name   string
		column string
		want   any
	}{
		{name: "an integer", column: "i", want: "1"},
		{name: "a decimal", column: "d", want: "2.5"},
		{name: "a boolean", column: "b", want: "true"},
		{name: "a geometry", column: geometryColumn, want: pointA},
	}
	features := `{"type":"Feature","properties":{"i":1,"d":2.5,"b":true},"geometry":` + pointA + `}`
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, "roads.geojson", []byte(setupGeoJSON("", features)))
			_, rows := streamOf(t, r, src, []datafile.Wanted{{Column: c.column, Type: schema.Text}})
			assert.Equal(t, [][]any{{c.want}}, rows)
		})
	}
}

func Test_Reader_Stream_CSV_NoLayer(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := csvSource(t, contents)
	_, rows := streamOf(t, r, src, setupWanted(t, r, src))
	assert.Equal(t, [][]any{{int64(1)}}, rows)
}
