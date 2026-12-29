package schema

import "slices"

// Contract returns the tables as a version of an API gives them, on or off: those in place for the
// current one of the main API, asked by name or "". False when there is no such version.
func (s *Schema) Contract(api, name string) (*Schema, bool) {
	switch version, standing := s.Named(api, name); standing {
	case CurrentVersion:
		return s, true
	case FrozenVersion:
		return s.Projected(version), true
	default:
		return nil, false
	}
}

// Projected returns the tables as the version serves them, under its names: what the contract of a
// version is made from. A relation to a table it does not serve points at nothing.
func (s *Schema) Projected(version Version) *Schema {
	projected := &Schema{Tables: map[string]*Table{}, Functions: s.Functions,
		Deprecated: version.DeprecatedAt != nil}
	for _, served := range version.Tables {
		if table := s.Tables[served.Table]; table != nil {
			projected.Tables[served.Name] = projectedTable(table, served, version.VersionContent)
		}
	}
	return projected
}

func projectedTable(table *Table, served VersionTable, content VersionContent) *Table {
	names := map[string]string{}
	for _, field := range served.Fields {
		names[field.Field] = field.Name
	}
	projected := &Table{Name: served.Name, API: table.API, Roles: table.Roles, Realtime: table.Realtime,
		Allows: served.Allows,
		Public: projectedPublic(table.Public, names), byName: map[string]*Field{}}
	for _, field := range table.Fields {
		name, kept := names[field.Name]
		if !kept {
			continue
		}
		renamed := *field
		renamed.Name, renamed.Target = name, projectedTarget(field.Target, content)
		projected.add(&renamed)
	}
	return projected
}

func projectedTarget(target string, content VersionContent) string {
	if target == FilesTable {
		return target
	}
	served, known := content.Serving(target)
	if !known || !served.Allowing(OpRead) {
		return ""
	}
	return served.Name
}

// projectedPublic keeps the fields a visitor reads; the condition on the records stays the table's.
func projectedPublic(public *Public, names map[string]string) *Public {
	if public == nil {
		return nil
	}
	projected := &Public{Where: map[string]any{}}
	for _, field := range public.Fields {
		if name, kept := names[field]; kept {
			projected.Fields = append(projected.Fields, name)
		} else if slices.Contains(listable, field) {
			projected.Fields = append(projected.Fields, field)
		}
	}
	return projected
}
