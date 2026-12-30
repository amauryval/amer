package tiles

import "strconv"

const (
	maxZoom = 22
	// origin is the half side of the Web Mercator world, in metres.
	origin = 20037508.342789244
	// extent and buffer are the side of a tile and of its margin, in the units of its coordinates.
	extent = 4096
	buffer = 64
	// pixels is the side of a tile on the screen.
	pixels = 256
)

// Tile is one tile of the Web Mercator grid, the first row being the northern one.
type Tile struct{ Z, X, Y int }

// ParseTile reads a tile as written in an address, false for what is outside the grid.
func ParseTile(z, x, y string) (Tile, bool) {
	var read [3]int
	for i, text := range []string{z, x, y} {
		value, err := strconv.Atoi(text)
		if err != nil || value < 0 {
			return Tile{}, false
		}
		read[i] = value
	}
	tile := Tile{Z: read[0], X: read[1], Y: read[2]}
	if tile.Z > maxZoom || tile.X >= 1<<tile.Z || tile.Y >= 1<<tile.Z {
		return Tile{}, false
	}
	return tile, true
}

// square is a rectangle of the Web Mercator plane.
type square struct{ xmin, ymin, xmax, ymax float64 }

func (t Tile) span() float64 {
	return 2 * origin / float64(int(1)<<t.Z)
}

func (t Tile) bounds() square {
	span := t.span()
	x, y := -origin+float64(t.X)*span, origin-float64(t.Y)*span
	return square{x, y - span, x + span, y}
}

// buffered is the tile with its margin, within the world.
func (t Tile) buffered() square {
	bounds, margin := t.bounds(), t.span()*buffer/extent
	return square{max(bounds.xmin-margin, -origin), max(bounds.ymin-margin, -origin),
		min(bounds.xmax+margin, origin), min(bounds.ymax+margin, origin)}
}

// middle is the pixel at the centre of the tile.
func (t Tile) middle() square {
	bounds, half := t.bounds(), t.span()/pixels/2
	x, y := (bounds.xmin+bounds.xmax)/2, (bounds.ymin+bounds.ymax)/2
	return square{x - half, y - half, x + half, y + half}
}
