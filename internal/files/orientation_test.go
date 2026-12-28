package files

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tolerance = 40

func assertCorners(t *testing.T, img image.Image, want [4]color.NRGBA) {
	t.Helper()
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	points := [4]image.Point{
		{bounds.Min.X + w/4, bounds.Min.Y + h/4},
		{bounds.Min.X + 3*w/4, bounds.Min.Y + h/4},
		{bounds.Min.X + w/4, bounds.Min.Y + 3*h/4},
		{bounds.Min.X + 3*w/4, bounds.Min.Y + 3*h/4},
	}
	for i, p := range points {
		got := color.NRGBAModel.Convert(img.At(p.X, p.Y)).(color.NRGBA)
		assert.InDelta(t, want[i].R, got.R, tolerance, "corner %d red", i)
		assert.InDelta(t, want[i].G, got.G, tolerance, "corner %d green", i)
		assert.InDelta(t, want[i].B, got.B, tolerance, "corner %d blue", i)
	}
}

func assertReduction(t *testing.T, content []byte, wantHeight int, want [4]color.NRGBA) {
	t.Helper()
	dir, _ := setupDir(t)
	reduced, made := setupReduce(t, dir, content, "a.jpg", 256)
	require.True(t, made)
	assert.NotContains(t, string(bodyOf(t, reduced)), "Exif")
	decoded := decodedOf(t, reduced)
	assert.Equal(t, 256, decoded.Bounds().Dx())
	assert.Equal(t, wantHeight, decoded.Bounds().Dy())
	assertCorners(t, decoded, want)
}

func Test_Dir_Reduce_orientation(t *testing.T) {
	cases := []struct {
		name       string
		turn       uint16
		want       [4]color.NRGBA
		wantHeight int
	}{
		{name: "orientation 1", turn: 1, want: [4]color.NRGBA{red, green, blue, yellow}, wantHeight: 192},
		{name: "orientation 2", turn: 2, want: [4]color.NRGBA{green, red, yellow, blue}, wantHeight: 192},
		{name: "orientation 3", turn: 3, want: [4]color.NRGBA{yellow, blue, green, red}, wantHeight: 192},
		{name: "orientation 4", turn: 4, want: [4]color.NRGBA{blue, yellow, red, green}, wantHeight: 192},
		{name: "orientation 5", turn: 5, want: [4]color.NRGBA{red, blue, green, yellow}, wantHeight: 341},
		{name: "orientation 6", turn: 6, want: [4]color.NRGBA{blue, red, yellow, green}, wantHeight: 341},
		{name: "orientation 7", turn: 7, want: [4]color.NRGBA{yellow, green, blue, red}, wantHeight: 341},
		{name: "orientation 8", turn: 8, want: [4]color.NRGBA{green, yellow, red, blue}, wantHeight: 341},
	}
	for _, c := range cases {
		for _, mark := range []string{"II", "MM"} {
			t.Run(c.name+" "+mark, func(t *testing.T) {
				assertReduction(t, setupOrientedJPEG(t, 512, 384, mark, c.turn), c.wantHeight, c.want)
			})
		}
	}
}

func Test_Dir_Reduce_brokenExif(t *testing.T) {
	upright := [4]color.NRGBA{red, green, blue, yellow}
	cases := []struct {
		name    string
		content []byte
	}{
		{name: "an Exif cut short", content: setupJPEG(t, setupQuadrants(512, 384), setupExif(setupTIFF("II", 0x2A, 0x0112, 3, 6)[:14]))},
		{name: "an unknown tag", content: setupJPEG(t, setupQuadrants(512, 384), setupExif(setupTIFF("II", 0x2A, 0x010F, 3, 6)))},
		{name: "an orientation of 9", content: setupOrientedJPEG(t, 512, 384, "II", 9)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertReduction(t, c.content, 192, upright)
		})
	}
}
