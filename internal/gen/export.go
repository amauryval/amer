package gen

import (
	"slices"

	"github.com/amauryval/amer/internal/export"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// exportOperation is the export of a table: the parameters of its list but those of a page, and
// those of the file.
func exportOperation(table string, fields []*schema.Field) operation {
	var names, geometries []string
	for _, field := range fields {
		names = append(names, field.Name)
		if field.Type == schema.Geometry {
			geometries = append(geometries, field.Name)
		}
	}
	formats := export.Formats()
	if len(geometries) == 0 {
		formats = slices.DeleteFunc(formats, func(f export.Format) bool { return f == export.GeoJSON })
	}
	format := queryParameter(export.ParamFormat, object{"type": "string", "enum": formats})
	format["required"] = true
	parameters := []object{format,
		listParameter(rules.ParamFields, object{"type": "string", "enum": names}, false),
		queryParameter(export.ParamRaw, object{"type": "boolean", "default": false}),
		queryParameter(export.ParamSeparator,
			object{"type": "string", "enum": export.Separators(), "default": export.Comma})}
	if len(geometries) > 0 {
		parameters = append(parameters,
			queryParameter(export.ParamGeometry, object{"type": "string", "enum": geometries}),
			queryParameter(rules.ParamSRID, object{"type": "integer", "minimum": 1, "maximum": 999999}))
	}
	for _, parameter := range listParameters(fields, false) {
		if name := parameter["name"]; name != rules.ParamLimit && name != rules.ParamCursor {
			parameters = append(parameters, parameter)
		}
	}
	files := object{}
	for _, one := range formats {
		files[one.ContentType()] = object{"schema": object{"type": "string", "format": "binary"}}
	}
	return operation{
		id: component("export", table), access: accessRules, parameters: parameters,
		success:  object{"200": object{"description": "The file", "content": files}},
		failures: []int{400, 401, 403, 404, 405, 422, 429, 500, 503, 507},
	}
}
