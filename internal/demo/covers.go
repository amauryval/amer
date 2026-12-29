package demo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	coverWidth  = 160
	coverHeight = 240
)

type colour struct {
	name  string
	paint color.RGBA
}

// colours are one by genre, in their order.
func colours() []colour {
	return []colour{
		{"rouge", color.RGBA{R: 180, G: 52, B: 52, A: 255}},
		{"orange", color.RGBA{R: 214, G: 118, B: 40, A: 255}},
		{"jaune", color.RGBA{R: 205, G: 166, B: 42, A: 255}},
		{"vert", color.RGBA{R: 62, G: 132, B: 78, A: 255}},
		{"turquoise", color.RGBA{R: 40, G: 138, B: 142, A: 255}},
		{"bleu", color.RGBA{R: 48, G: 98, B: 172, A: 255}},
		{"indigo", color.RGBA{R: 68, G: 68, B: 138, A: 255}},
		{"violet", color.RGBA{R: 122, G: 72, B: 150, A: 255}},
		{"rose", color.RGBA{R: 190, G: 82, B: 128, A: 255}},
		{"brun", color.RGBA{R: 128, G: 90, B: 60, A: 255}},
		{"gris", color.RGBA{R: 108, G: 114, B: 124, A: 255}},
		{"noir", color.RGBA{R: 42, G: 44, B: 52, A: 255}},
	}
}

func colourNames() []string {
	var names []string
	for _, c := range colours() {
		names = append(names, c.name)
	}
	return names
}

// keepCovers draws the cover of each genre, keeps it as a public file and returns their ids.
func (l *loading) keepCovers(ctx context.Context) ([]string, error) {
	for rank, c := range colours() {
		if err := l.keepCover(ctx, rank, c); err != nil {
			return nil, fmt.Errorf("keep the cover %q: %w", c.name, err)
		}
	}
	return slices.Clone(l.files), nil
}

func (l *loading) keepCover(ctx context.Context, rank int, c colour) error {
	content, err := drawCover(rank, c.paint)
	if err != nil {
		return err
	}
	_, err = l.keepFile(ctx, "couverture-"+c.name+".png", content)
	return err
}

// keepFile keeps a content as a public file, noted to be removed should the loading fail.
func (l *loading) keepFile(ctx context.Context, name string, content []byte) (string, error) {
	data, err := l.Contents.Keep(bytes.NewReader(content), name)
	if err != nil {
		return "", err
	}
	file, err := l.Store.CreateFile(ctx, administrator(), store.NewFile{Name: name, Source: data})
	if err != nil {
		return "", err
	}
	id, ok := file[schema.ColumnID].(string)
	if !ok {
		return "", errors.New("a file without id")
	}
	l.files = append(l.files, id)
	return id, nil
}

// drawCover draws a spine, a title band and a shape of its own: a disc, a diamond or a triangle,
// higher or lower, smaller or larger.
func drawCover(rank int, background color.RGBA) ([]byte, error) {
	paper := color.RGBA{R: 244, G: 238, B: 224, A: 255}
	cover := image.NewRGBA(image.Rect(0, 0, coverWidth, coverHeight))
	middle, size := 130+rank/3*10, 34+rank%4*4
	for y := range coverHeight {
		for x := range coverWidth {
			spine := x >= 10 && x < 16
			band := x >= 30 && x < coverWidth-18 && y >= 30 && y < 56
			painted := background
			if spine || band || inShape(rank%3, x-coverWidth/2, y-middle, size) {
				painted = paper
			}
			cover.SetRGBA(x, y, painted)
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, cover); err != nil {
		return nil, fmt.Errorf("draw a cover: %w", err)
	}
	return out.Bytes(), nil
}

// inShape reports whether a point, told from the centre, is in the shape of that size.
func inShape(shape, x, y, size int) bool {
	switch shape {
	case 0:
		return x*x+y*y <= size*size
	case 1:
		return max(x, -x)+max(y, -y) <= size
	default:
		return y >= -size && y <= size && 2*max(x, -x) <= y+size
	}
}
