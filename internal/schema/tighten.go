package schema

import "slices"

// Tightened lists the checks of what a field takes after and did not before, on the values in place;
// before is the zero value for a new table. Required and unique are SQLite's to refuse.
func Tightened(before, after Existing) []Check {
	var old []FieldDefinition
	if before.Table != nil {
		old = before.Definition().Fields
	}
	current := after.Definition().Fields
	p := &plan{w: &wantedTable{name: after.Table.Name}}
	var checks []Check
	for _, wanted := range current {
		former, known := fieldNamed(old, wanted.Name)
		if !known && onlyRenamed(old, current, wanted) {
			continue
		}
		field := after.Table.Field(wanted.Name)
		held := &FieldDefinition{Name: wanted.Name, Type: wanted.Type, Accept: former.Accept}
		if check, tightened := p.acceptCheck(&pair{wanted: wanted, old: held, field: field}); tightened {
			checks = append(checks, check)
		}
		if wanted.Type.IsList() {
			continue
		}
		changed := former.Type != wanted.Type || former.Table != wanted.Table
		if field.Type == Geometry && (changed || former.Shape != wanted.Shape) {
			checks = append(checks, shapeCheck(field, "fields."+wanted.Name, Quote(after.Table.Name), Quote(wanted.Name)))
		}
		if probed := probe(&pair{wanted: wanted, old: &former, field: field}, changed); probed != nil {
			checks = append(checks, Check{Path: "fields." + wanted.Name, Probe: probed,
				Query: "SELECT " + Quote(wanted.Name) + " FROM " + Quote(after.Table.Name) +
					" WHERE " + Quote(wanted.Name) + " IS NOT NULL"})
		}
	}
	return checks
}

func fieldNamed(fields []FieldDefinition, name string) (FieldDefinition, bool) {
	i := slices.IndexFunc(fields, func(f FieldDefinition) bool { return f.Name == name })
	if i < 0 {
		return FieldDefinition{}, false
	}
	return fields[i], true
}

// onlyRenamed reports a new name for a field gone that took the same values.
func onlyRenamed(old, current []FieldDefinition, wanted FieldDefinition) bool {
	return slices.ContainsFunc(old, func(former FieldDefinition) bool {
		_, kept := fieldNamed(current, former.Name)
		return !kept && sameJSON(takenBy(former), takenBy(wanted))
	})
}

// takenBy is what says which values a field takes.
func takenBy(field FieldDefinition) FieldDefinition {
	return FieldDefinition{Type: field.Type, Table: field.Table, Pattern: field.Pattern, Min: field.Min,
		Max: field.Max, Values: field.Values, Accept: field.Accept,
		Shape: field.Shape, SRID: field.SRID}
}
