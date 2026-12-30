package gen

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const typeArray = "array"

// geometryForm is one GeoJSON type, with its member beside the type as TypeScript and OpenAPI say it.
type geometryForm struct {
	name, member, typescript string
	schema                   object
}

var (
	positionSchema = object{"type": typeArray, "items": object{"type": "number"}, "minItems": 2, "maxItems": 3}
	lineSchema     = arrayOf(positionSchema, 2)
	polygonSchema  = arrayOf(arrayOf(positionSchema, 4), 1)
)

// singleShapes are the shapes whose geometries a collection holds.
var singleShapes = []schema.Shape{schema.PointShape, schema.LineStringShape, schema.PolygonShape}

// geometryForms are the GeoJSON types each shape takes.
var geometryForms = withCollection(map[schema.Shape][]geometryForm{
	schema.PointShape: {
		{"Point", coordinatesMember, "Position", positionSchema},
		{"MultiPoint", coordinatesMember, "Position[]", arrayOf(positionSchema, 1)},
	},
	schema.LineStringShape: {
		{"LineString", coordinatesMember, "Position[]", lineSchema},
		{"MultiLineString", coordinatesMember, "Position[][]", arrayOf(lineSchema, 1)},
	},
	schema.PolygonShape: {
		{"Polygon", coordinatesMember, "Position[][]", polygonSchema},
		{"MultiPolygon", coordinatesMember, "Position[][][]", arrayOf(polygonSchema, 1)},
	},
})

const coordinatesMember = "coordinates"

// withCollection adds the form of a collection, any mix of the forms given.
func withCollection(forms map[schema.Shape][]geometryForm) map[schema.Shape][]geometryForm {
	var names []string
	var parts []any
	for _, shape := range singleShapes {
		for _, form := range forms[shape] {
			names = append(names, form.name)
			parts = append(parts, form.object())
		}
	}
	forms[schema.CollectionShape] = []geometryForm{{"GeometryCollection", "geometries",
		"(" + strings.Join(names, " | ") + ")[]", object{"type": typeArray, "items": object{"oneOf": parts}}}}
	return forms
}

func (f geometryForm) object() object {
	return objectSchema(ordered{
		{"type", object{"type": typeString, "enum": []any{f.name}}},
		{f.member, f.schema},
	}, []string{"type", f.member}, true)
}

func arrayOf(items object, least int) object {
	return object{"type": typeArray, "items": items, "minItems": least}
}

func geometrySchema(field *schema.Field) object {
	var forms []any
	for _, form := range geometryForms[field.Shape] {
		forms = append(forms, form.object())
	}
	if nullable(field) {
		forms = append(forms, object{"type": typeNull})
	}
	return object{"oneOf": forms, "x-srid": field.SRID}
}

func holdsGeometry(fields []*schema.Field) bool {
	return slices.ContainsFunc(fields, func(field *schema.Field) bool { return field.Type == schema.Geometry })
}

// answersGeometry reports a geometry in a read of those fields, or of the records they may include.
func answersGeometry(s *schema.Schema, fields []*schema.Field) bool {
	return holdsGeometry(fields) || slices.ContainsFunc(fields, func(field *schema.Field) bool {
		target := s.Tables[field.Target]
		return target != nil && holdsGeometry(target.Fields)
	})
}

// readSchema is the record a read answers, a geometry being also the text the geometry parameter asks.
func readSchema(fields []*schema.Field) object {
	return propertiesSchema(fields, func(field *schema.Field) object {
		described := valueSchema(field)
		if field.Type == schema.Geometry {
			forms, _ := described["oneOf"].([]any)
			described["oneOf"] = append(forms, object{"type": typeString})
		}
		return described
	})
}

func geometryNames(shape schema.Shape) []string {
	var names []string
	for _, form := range geometryForms[shape] {
		names = append(names, form.name)
	}
	return names
}

// writeGeometries writes the GeoJSON types the fields read or written use, each once.
func writeGeometries(out *bytes.Buffer, s *schema.Schema, visitor, user rules.Who) {
	var shapes []schema.Shape
	for _, table := range slices.Concat(readTables(s, visitor), readTables(s, user), writableTables(s, user)) {
		for _, field := range table.fields {
			if field.Type != schema.Geometry {
				continue
			}
			shapes = append(shapes, field.Shape)
			if field.Shape == schema.CollectionShape {
				shapes = append(shapes, singleShapes...)
			}
		}
	}
	if len(shapes) == 0 {
		return
	}
	slices.Sort(shapes)
	shapes = slices.Compact(shapes)
	out.WriteString("export type Position = [number, number, number?]\n\n")
	for _, shape := range shapes {
		for _, form := range geometryForms[shape] {
			fmt.Fprintf(out, "export interface %s {\n    type: %s\n    %s: %s\n}\n\n",
				form.name, quoted(form.name), form.member, form.typescript)
		}
	}
}
