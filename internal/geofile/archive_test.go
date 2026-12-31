package geofile

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/schema"
)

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
