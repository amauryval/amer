package geofile

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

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

func Test_Reader_Stream_CSV_NoLayer(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := csvSource(t, contents)
	_, rows := streamOf(t, r, src, setupWanted(t, r, src))
	assert.Equal(t, [][]any{{int64(1)}}, rows)
}
