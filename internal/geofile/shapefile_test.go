package geofile

import (
	"bytes"
	"encoding/json"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/schema"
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

func Test_Reader_Stream_Shapefile_Texts(t *testing.T) {
	parts := setupShapeParts(t, roadsRows)
	delete(parts, ".cpg")
	parts[".dbf"] = bytes.ReplaceAll(parts[".dbf"], []byte("\xc3\xa9"), []byte("\xe9 "))
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupFile(t, contents, "roads.zip", setupZip(t, shapeEntries("roads", parts, strings.ToLower)))
	_, rows := streamOf(t, r, src, setupWanted(t, r, src))
	assert.Equal(t, [][]any{{int64(1), "café", json.RawMessage(pointA)}, {int64(2), "b", json.RawMessage(pointB)}}, rows)
}

func Test_Reader_Layers_Shapefile_Room(t *testing.T) {
	contents := setupContents(t)
	r := setupReaderWith(t, contents, setupRoom(disk.ErrFull), maxRead)
	_, err := r.Layers(t.Context(), shapefileSource(t, contents))
	assert.ErrorIs(t, err, disk.ErrFull)
}

func Test_Reader_Layers_Shapefile_Size(t *testing.T) {
	contents := setupContents(t)
	r := setupReaderWith(t, contents, setupRoom(nil), 100)
	_, err := r.Layers(t.Context(), shapefileSource(t, contents))
	assert.Equal(t, []schema.Problem{{Path: "size", Code: schema.CodeMax, Params: map[string]any{"max": int64(100)}}},
		problemsOf(t, err))
}

func Test_Reader_Layers_Shapefile_Names(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	entries := shapeEntries("../../a", setupShapeParts(t, roadsRows), strings.ToLower)
	src := setupFile(t, contents, "roads.zip", setupZip(t, entries))
	found, err := r.Layers(t.Context(), src)
	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, namesOf(found))
	assert.NoFileExists(t, filepath.Join(contents.Cache(), "a.shp"))
	requireWorkEmpty(t, contents)
}

func Test_Reader_Stream_Shapefile_CPG1252(t *testing.T) {
	cases := []struct {
		name string
		cpg  string
	}{
		{name: "a .cpg naming 1252", cpg: "1252"},
		{name: "a .cpg naming windows-1252", cpg: "windows-1252"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, "roads.zip", cpgZip(t, c.cpg))
			_, rows := streamOf(t, r, src, setupWanted(t, r, src))
			assert.Equal(t, [][]any{{int64(1), "café", json.RawMessage(pointA)}, {int64(2), "b", json.RawMessage(pointB)}}, rows)
		})
	}
}

func Test_Reader_Layers_Shapefile_UnknownCPG(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupFile(t, contents, "roads.zip", cpgZip(t, "EBCDIC"))
	_, err := r.Layers(t.Context(), src)
	failed := failureOf(t, err)
	assert.Equal(t, datafile.CodeUnreadable, failed.Code)
	assert.Equal(t, map[string]any{"reason": datafile.ReasonContent}, failed.Params)
	requireWorkEmpty(t, contents)
}
