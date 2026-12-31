package schema

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// ParseSRID reads the EPSG code of a projection asked, a whole number a field could have.
func ParseSRID(text string) (int, *Problem) {
	least, most := float64(minSRID), float64(maxSRID)
	code := Field{Type: Integer, Min: &least, Max: &most}
	value, problem := code.Parse(text)
	if problem == nil {
		_, problem = code.Check(value)
	}
	if problem != nil {
		return 0, problem
	}
	return int(value.(int64)), nil
}

// Projection is what of an answer is to be given in another projection than its own.
type Projection struct {
	SRID int
	// Needed says the answer holds a geometry field of another projection, empty or not.
	Needed     bool
	Geometries []*Projected
}

// Add takes a stored geometry of the projection from, and returns the value of its record.
func (p *Projection) Add(stored any, from int, wkt bool) any {
	text, ok := stored.(string)
	if !ok {
		return nil
	}
	added := &Projected{From: from, stored: text, wkt: wkt}
	p.Geometries = append(p.Geometries, added)
	return added
}

// Projected is one geometry of an answer, written as null until converted.
type Projected struct {
	From    int
	stored  string
	wkt     bool
	read    geometry
	written []byte
}

// Positions reads the geometry and gives x and y of each of its positions, false when it is none.
func (g *Projected) Positions() ([][2]float64, bool) {
	read, ok := readGeometry([]byte(g.stored))
	if !ok {
		return nil, false
	}
	g.read = read
	var positions [][2]float64
	read.positions(func(at []any) {
		if xy, isPosition := position(at); isPosition {
			positions = append(positions, [2]float64{xy[0], xy[1]})
		}
	})
	return positions, true
}

// Write gives the geometry its positions of another projection, in the order of Positions, with that
// many decimals at most, its altitudes kept. One position not finite leaves it null.
func (g *Projected) Write(positions [][2]float64, decimals int) error {
	for _, at := range positions {
		for _, value := range at {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return nil
			}
		}
	}
	next, found, flat := 0, false, false
	g.read.positions(func(at []any) {
		at[0], at[1] = rounded(positions[next][0], decimals), rounded(positions[next][1], decimals)
		next++
		found, flat = true, flat || len(at) < 3
	})
	var value any = g.read
	if g.wkt {
		value = g.read.wkt(found && !flat)
	}
	written, err := json.Marshal(value)
	g.written = written
	return err
}

// Converted is the geometry written in the projection asked, false when it could not be.
func (g *Projected) Converted() (string, bool) {
	return string(g.written), g.written != nil
}

// MarshalJSON writes the geometry converted, or null.
func (g *Projected) MarshalJSON() ([]byte, error) {
	if g.written == nil {
		return []byte("null"), nil
	}
	return g.written, nil
}

func rounded(value float64, decimals int) json.Number {
	written := strconv.FormatFloat(value, 'f', decimals, 64)
	if strings.Contains(written, ".") {
		written = strings.TrimRight(strings.TrimRight(written, "0"), ".")
	}
	if written == "-0" {
		written = "0"
	}
	return json.Number(written)
}
