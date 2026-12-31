package geofile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
)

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
