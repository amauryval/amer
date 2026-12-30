package datafile

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Reader_Tiled_Covering(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	plain := setupTiled(t, r, setupGeoParquet(t, contents, scatter), "geom", nil)
	wantCount, wantBox := setupExtent(t, plain)
	windows := []schema.Window{
		{},
		{PixelX: 1, PixelY: 1},
		{Area: &schema.Box{XMin: 0, XMax: 2, YMin: 0, YMax: 1}},
	}
	cases := []struct {
		name string
		src  Source
	}{
		{name: "bbox covering", src: setupCovered(t, contents, scatter)},
		{name: "covering of columns the file lacks", src: setupGeoParquetMeta(t, contents, scatter,
			strings.ReplaceAll(bboxGeo, `["bbox",`, `["nope",`))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tiled := setupTiled(t, r, c.src, "geom", nil)
			for _, window := range windows {
				assert.Equal(t, setupObjects(t, plain, window), setupObjects(t, tiled, window))
			}
			count, box := setupExtent(t, tiled)
			assert.Equal(t, wantCount, count)
			assert.Equal(t, wantBox, box)
		})
	}
}

func Test_boxesOf(t *testing.T) {
	cases := []struct {
		name string
		geo  string
		want []string
	}{
		{name: "malformed", geo: `{"columns":`},
		{name: "no covering", geo: `{"columns":{"geom":{"encoding":"WKB"}}}`},
		{name: "incomplete covering", geo: strings.Replace(bboxGeo, `,"ymax":["bbox","ymax"]`, "", 1)},
		{name: "path of one name", geo: strings.Replace(bboxGeo, `["bbox","xmin"]`, `["xmin"]`, 1)},
		{name: "complete covering", geo: bboxGeo, want: []string{"geom"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, slices.Sorted(maps.Keys(boxesOf(c.geo))))
		})
	}
}
