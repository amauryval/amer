package schema

import (
	"encoding/json"
	"strings"
)

// WKT writes a stored geometry as the OGC writes it, its numbers as they were received. What is no
// geometry is returned as it is.
func WKT(stored any) any {
	text, _ := stored.(string)
	read, ok := readGeometry([]byte(text))
	if !ok {
		return stored
	}
	found, flat := false, false
	read.positions(func(at []any) { found, flat = true, flat || len(at) < 3 })
	return read.wkt(found && !flat)
}

// wkt writes a geometry read, with its altitudes when z.
func (g geometry) wkt(z bool) string {
	name := strings.ToUpper(g.Type)
	if z {
		name += " Z"
	}
	if g.Type == collectionType {
		if len(g.Geometries) == 0 {
			return name + " EMPTY"
		}
		parts := make([]string, len(g.Geometries))
		for i, part := range g.Geometries {
			parts[i] = part.wkt(z)
		}
		return name + " " + parenthesized(parts)
	}
	list := g.Coordinates.([]any)
	switch g.Type {
	case "Point":
		return name + " (" + writtenPosition(list, z) + ")"
	case "MultiPoint":
		points := make([]string, len(list))
		for i, one := range list {
			points[i] = "(" + writtenPosition(one.([]any), z) + ")"
		}
		return name + " " + parenthesized(points)
	default:
		return name + " " + writtenList(list, z)
	}
}

// writtenList writes a line, or a list of lists of positions.
func writtenList(list []any, z bool) string {
	parts := make([]string, len(list))
	for i, one := range list {
		inner := one.([]any)
		if isNumberList(inner) {
			parts[i] = writtenPosition(inner, z)
		} else {
			parts[i] = writtenList(inner, z)
		}
	}
	return parenthesized(parts)
}

func writtenPosition(at []any, z bool) string {
	if !z {
		at = at[:2]
	}
	numbers := make([]string, len(at))
	for i, number := range at {
		numbers[i] = string(number.(json.Number))
	}
	return strings.Join(numbers, " ")
}

func parenthesized(parts []string) string {
	return "(" + strings.Join(parts, ", ") + ")"
}
