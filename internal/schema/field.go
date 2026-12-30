package schema

import (
	"regexp"
	"slices"
)

// OnDelete is what deleting the record pointed at does to the one pointing.
type OnDelete string

// The choices of on_delete.
const (
	Refuse  OnDelete = "refuse"
	Cascade OnDelete = "cascade"
	Empty   OnDelete = "empty"
)

// Field is one field of a table.
type Field struct {
	Name       string
	Type       Type
	Required   bool
	Unique     bool
	HasDefault bool
	Pattern    string
	Min, Max   *float64
	Values     []any // in stored form
	Target     string
	OnDelete   OnDelete
	Accept     []string // the types of files a file field takes, nil for any
	Shape      Shape    // what a geometry field holds, "" for any other
	SRID       int      // the EPSG code of the coordinates of a geometry, never interpreted
	pattern    *regexp.Regexp
}

// Regexp is the expression a value matches whole, "" when the field has no pattern.
func (f *Field) Regexp() string {
	if f.pattern == nil {
		return ""
	}
	return f.pattern.String()
}

// Served reports whether the field is part of the API.
func (f *Field) Served() bool {
	return f.Type != ""
}

// SystemField describes a column every record has, as a read types it; it is never empty.
func SystemField(name string) *Field {
	types := map[string]Type{ColumnID: Text, ColumnCreatedAt: Instant, ColumnUpdatedAt: Instant, ColumnVersion: Integer}
	return &Field{Name: name, Type: types[name], Required: true}
}

// Can reports whether the type of the field has that ability.
func (f *Field) Can(ability Ability) bool {
	return kinds[f.Type].abilities&ability != 0
}

// Parse turns the text of a query into the stored form of a value of the field.
func (f *Field) Parse(text string) (any, *Problem) {
	if parse := kinds[f.Type].parse; parse != nil {
		if value, ok := parse(text); ok {
			return value, nil
		}
	}
	return nil, f.problem(CodeType, f.typeParams())
}

// Convert turns a given value into the value of a record, checking its type alone.
func (f *Field) Convert(given any) (any, *Problem) {
	if given == nil && !f.Type.IsList() {
		return nil, nil
	}
	value, ok := kinds[f.Type].convert(given)
	if !ok {
		return nil, f.problem(CodeType, f.typeParams())
	}
	return value, nil
}

// Check turns a given value into its stored form and returns the first constraint it breaks.
func (f *Field) Check(given any) (any, *Problem) {
	value, problem := f.Convert(given)
	if problem != nil {
		return nil, problem
	}
	if value == nil {
		if f.Required {
			return nil, f.problem(CodeRequired, nil)
		}
		return nil, nil
	}
	stored := kinds[f.Type].store(value)
	return stored, f.constraint(value, stored)
}

// Serve turns a stored value into the value of a record.
func (f *Field) Serve(stored any) any {
	if stored == nil {
		return nil
	}
	return kinds[f.Type].serve(stored)
}

func (f *Field) constraint(value, stored any) *Problem {
	if list, ok := value.([]string); ok {
		sorted := slices.Sorted(slices.Values(list))
		if len(slices.Compact(sorted)) != len(list) {
			return f.problem(CodeDuplicate, nil)
		}
		return nil
	}
	if f.Shape != "" && !f.Shape.takes(stored) {
		return f.problem(CodeShape, map[string]any{"shape": string(f.Shape)})
	}
	if f.pattern != nil && !f.pattern.MatchString(value.(string)) {
		return f.problem(CodePattern, map[string]any{"pattern": f.Pattern})
	}
	if f.Min != nil || f.Max != nil {
		size := kinds[f.Type].measure(value)
		if f.Min != nil && size < *f.Min {
			return f.problem(CodeMin, map[string]any{"min": *f.Min})
		}
		if f.Max != nil && size > *f.Max {
			return f.problem(CodeMax, map[string]any{"max": *f.Max})
		}
	}
	if f.Values != nil && !slices.Contains(f.Values, stored) {
		return f.problem(CodeValues, map[string]any{"values": f.Values})
	}
	return nil
}

func (f *Field) typeParams() map[string]any {
	if !f.Served() {
		return nil
	}
	return map[string]any{"type": string(f.Type)}
}

func (f *Field) problem(code string, params map[string]any) *Problem {
	return &Problem{Path: f.Name, Code: code, Params: params}
}
