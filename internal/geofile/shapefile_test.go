package geofile

import (
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Reader_Layers_Shapefile(t *testing.T) {
	parts := setupShapeParts(t, roadsRows)
	noPRJ := maps.Clone(parts)
	delete(noPRJ, ".prj")
	pair := shapeEntries("north", parts, strings.ToLower)
	maps.Copy(pair, shapeEntries("south", parts, strings.ToLower))
	cases := []struct {
		name      string
		entries   map[string][]byte
		wantNames []string
		wantSRID  *int
	}{
		{name: "in a subfolder with upper-case suffixes", entries: shapeEntries("sub/roads", parts, strings.ToUpper),
			wantNames: []string{"roads"}, wantSRID: new(2154)},
		{name: "two .shp are two layers", entries: pair, wantNames: []string{"north", "south"}, wantSRID: new(2154)},
		{name: "without a .prj the srid is nil", entries: shapeEntries("roads", noPRJ, strings.ToLower),
			wantNames: []string{"roads"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, "roads.zip", setupZip(t, c.entries))
			found, err := r.Layers(t.Context(), src)
			require.NoError(t, err)
			assert.Equal(t, c.wantNames, namesOf(found))
			assert.Equal(t, c.wantSRID, found.Layers[0].SRID)
			requireWorkEmpty(t, contents)
		})
	}
}
