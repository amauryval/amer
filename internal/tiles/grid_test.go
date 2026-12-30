package tiles

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ParseTile(t *testing.T) {
	cases := []struct {
		name    string
		z, x, y string
		want    Tile
		wantOK  bool
	}{
		{name: "the root", z: "0", x: "0", y: "0", want: Tile{}, wantOK: true},
		{name: "the last tile of zoom 22", z: "22", x: "4194303", y: "4194303",
			want: Tile{Z: 22, X: 4194303, Y: 4194303}, wantOK: true},
		{name: "zoom 23", z: "23", x: "0", y: "0"},
		{name: "x at 2 to the zoom", z: "2", x: "4", y: "0"},
		{name: "y at 2 to the zoom", z: "2", x: "0", y: "4"},
		{name: "negative x", z: "2", x: "-1", y: "0"},
		{name: "negative zoom", z: "-1", x: "0", y: "0"},
		{name: "not a number", z: "1", x: "a", y: "0"},
		{name: "a fraction", z: "1", x: "0", y: "1.5"},
		{name: "empty", z: "", x: "0", y: "0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := ParseTile(c.z, c.x, c.y)
			assert.Equal(t, c.wantOK, ok)
			assert.Equal(t, c.want, got)
		})
	}
}
