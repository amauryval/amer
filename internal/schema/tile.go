package schema

// Window is what a tile reads of a geometry field, in the projection of the field. Area is nil when
// everything is read, PixelX and PixelY 0 when no object is merged.
type Window struct {
	Area           *Box
	PixelX, PixelY float64
}

// TileObject is one object of a tile: the stored geometry of a record, or, Geometry being "", the point
// at X and Y standing for the Count records merged there, ID being that of one of them.
type TileObject struct {
	ID       string
	Count    int64
	Geometry string
	X, Y     float64
	// Values are those of the properties asked, nil for an empty one.
	Values []any
}

// TileProperty is a field the objects of a tile carry, under the name it is served by.
type TileProperty struct {
	Name string
	Type Type
}

// MergedPixels is the side, in pixels, of the cells whose objects smaller than a pixel are merged.
const MergedPixels = 2
