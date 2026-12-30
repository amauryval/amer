package schema

import (
	"encoding/json"
	"math"
)

// BoxFunction is the SQL function the storage gives every connection, which answers the bounding box of a
// stored geometry as [[xmin,xmax,ymin,ymax]], NULL for none.
const BoxFunction = "_amer_box"

// BoxPrefix starts the names of the indexes of bounding boxes and of their triggers.
const BoxPrefix = "_box_"

// Box is the bounding box of a geometry, altitudes left out.
type Box struct{ XMin, XMax, YMin, YMax float64 }

// Measures is what a geometry measures on the ground, nil for what it has nothing of.
type Measures struct {
	Length    *float64    `json:"length"`    // of the lines, in metres
	Area      *float64    `json:"area"`      // of the polygons without their holes, in square metres
	Perimeter *float64    `json:"perimeter"` // of all the rings of the polygons, in metres
	Position  *[2]float64 `json:"position"`  // longitude and latitude of a lone point, in degrees of WGS 84
}

// BoxTable names the R*Tree of the bounding boxes of a geometry field. It ends with a point, so that
// no name SQLite derives from one is that of another.
func BoxTable(table, field string) string {
	return BoxPrefix + table + "." + field + "."
}

// BoxOf is the bounding box of a stored geometry, false for an empty collection or what is no geometry.
func BoxOf(text string) (Box, bool) {
	read, ok := readGeometry([]byte(text))
	box := Box{math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)}
	found := false
	if ok {
		read.positions(func(written []any) {
			at, _ := position(written)
			box.XMin, box.XMax = min(box.XMin, at[0]), max(box.XMax, at[0])
			box.YMin, box.YMax = min(box.YMin, at[1]), max(box.YMax, at[1])
			found = true
		})
	}
	return box, found
}

// positions calls visit on each position of a geometry read, those of its parts included.
func (g geometry) positions(visit func([]any)) {
	if list, ok := g.Coordinates.([]any); ok {
		eachPosition(list, visit)
	}
	for _, part := range g.Geometries {
		part.positions(visit)
	}
}

func eachPosition(list []any, visit func([]any)) {
	if isNumberList(list) {
		visit(list)
		return
	}
	for _, one := range list {
		eachPosition(one.([]any), visit)
	}
}

// isNumberList reports a position among the coordinates of a geometry read.
func isNumberList(list []any) bool {
	_, ok := list[0].(json.Number)
	return ok
}
