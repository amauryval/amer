package schema

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ServedError is a table or a field versions of the API serve, which can be neither deleted nor
// retyped. Field is "" for the table itself.
type ServedError struct {
	Table, Field string
	Versions     []string
}

func (e *ServedError) Error() string {
	what := "table " + e.Table
	if e.Field != "" {
		what += ", field " + e.Field
	}
	return fmt.Sprintf("%s is served by the versions %s", what, strings.Join(e.Versions, ", "))
}

// serving are the versions serving a table, or one of its fields when field is not "".
func serving(versions []Version, table, field string) []string {
	var names []string
	for _, version := range versions {
		holds := slices.ContainsFunc(version.Tables, func(t VersionTable) bool {
			return t.Table == table && (field == "" ||
				slices.ContainsFunc(t.Fields, func(f VersionField) bool { return f.Field == field }))
		})
		if holds {
			names = append(names, version.Name)
		}
	}
	return names
}

// followVersions has the versions follow a change of a table, adding to its effect those it moves,
// or refuses it for what they serve.
func followVersions(in Instance, change Change, effect *Effect) error {
	from, to := change.Table, change.Table
	if effect.Rename != nil {
		from, to = effect.Rename.From, effect.Rename.To
	}
	existing, known := in.Tables[from]
	if !known {
		return nil
	}
	kept := in.published().kept()
	if change.Drop {
		if versions := serving(kept, from, ""); versions != nil {
			return &ServedError{Table: from, Versions: versions}
		}
		return nil
	}
	fields, err := followedFields(kept, from, to, existing, change.Put)
	if err != nil {
		return err
	}
	moved := movedVersions(kept, from, to, fields)
	if len(moved) == 0 {
		return nil
	}
	if effect.Block == nil {
		effect.Block = &Block{}
	}
	effect.Block.versions = moved
	return nil
}

// followedFields gives the new name of each field kept, refusing what is served and not kept as is.
func followedFields(versions []Version, from, to string, existing Existing, put *Definition) (
	map[string]string, error,
) {
	names := map[string]string{}
	for _, old := range existing.Definition().Fields {
		i := slices.IndexFunc(put.Fields, func(f FieldDefinition) bool {
			return f.Was == old.Name || f.Was == "" && f.Name == old.Name
		})
		if i >= 0 {
			names[old.Name] = put.Fields[i].Name
		}
		if i >= 0 && sameKind(old, put.Fields[i], from, to) {
			continue
		}
		if holding := serving(versions, from, old.Name); holding != nil {
			return nil, &ServedError{Table: from, Field: old.Name, Versions: holding}
		}
	}
	return names, nil
}

// sameKind reports a field keeping its type, its geometry and the table it points at, renamed from to to.
func sameKind(old, given FieldDefinition, from, to string) bool {
	target := given.Table
	if target == to {
		target = from
	}
	return old.Type == given.Type && old.Table == target &&
		old.Shape == given.Shape && sameJSON(old.SRID, given.SRID)
}

// movedVersions returns, whole, the versions a rename of the table or of its fields changes.
func movedVersions(versions []Version, from, to string, fields map[string]string) map[string]*VersionContent {
	moved := map[string]*VersionContent{}
	for _, version := range versions {
		content := version.VersionContent
		content.Tables = slices.Clone(version.Tables)
		changed := false
		for i, table := range content.Tables {
			if table.Table != from {
				continue
			}
			renamed := table
			renamed.Table, renamed.Fields = to, slices.Clone(table.Fields)
			changed = changed || to != from
			for j, field := range renamed.Fields {
				if name, kept := fields[field.Field]; kept && name != field.Field {
					renamed.Fields[j].Field, changed = name, true
				}
			}
			content.Tables[i] = renamed
		}
		if changed {
			moved[version.Name] = &content
		}
	}
	return moved
}

// CheckServed refuses a step after which a version serves what is not there, or, when the step
// changed the tables, a field of another type than before under the same name.
func CheckServed(before, after *Schema, rename *TableRename) error {
	retyping := !maps.EqualFunc(before.Tables, after.Tables, sameShape)
	kept, former := after.Kept(), before.Kept()
	for _, version := range kept {
		for _, served := range version.Tables {
			table := after.Tables[served.Table]
			if table == nil {
				return &ServedError{Table: served.Table, Versions: serving(kept, served.Table, "")}
			}
			for _, field := range served.Fields {
				is := table.Field(field.Field)
				was := formerField(before, former, version.Name, served, field, rename)
				if is == nil || retyping && was != nil && retyped(was, is, rename) {
					return &ServedError{Table: served.Table, Field: field.Field,
						Versions: serving(kept, served.Table, field.Field)}
				}
			}
		}
	}
	return nil
}

// formerField is the field served as it was: the same one, or else the one served under that name.
func formerField(before *Schema, kept []Version, version string, served VersionTable, field VersionField,
	rename *TableRename,
) *Field {
	name := served.Table
	if rename != nil && name == rename.To {
		name = rename.From
	}
	if table := before.Tables[name]; table != nil && table.Field(field.Field) != nil {
		return table.Field(field.Field)
	}
	former, known := versionNamed(kept, version)
	if !known {
		return nil
	}
	for _, t := range former.Tables {
		if t.Name != served.Name || before.Tables[t.Table] == nil {
			continue
		}
		for _, f := range t.Fields {
			if f.Name == field.Name {
				return before.Tables[t.Table].Field(f.Field)
			}
		}
	}
	return nil
}

func retyped(was, is *Field, rename *TableRename) bool {
	target := was.Target
	if rename != nil && target == rename.From {
		target = rename.To
	}
	return was.Type != is.Type || target != is.Target || !sameGeometry(was, is)
}

// sameShape reports two tables whose fields have the same names, types, geometries and targets.
func sameShape(a, b *Table) bool {
	return len(a.Fields) == len(b.Fields) && !slices.ContainsFunc(a.Fields, func(field *Field) bool {
		other := b.Field(field.Name)
		return other == nil || other.Type != field.Type || other.Target != field.Target || !sameGeometry(other, field)
	})
}
