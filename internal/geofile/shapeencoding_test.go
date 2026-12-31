package geofile

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/datafile"
)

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
