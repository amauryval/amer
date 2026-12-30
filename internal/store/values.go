package store

import (
	"maps"
	"slices"
	"uuid"

	"github.com/amauryval/amer/internal/schema"
)

// writing is what one record is about to write, and all that is wrong with it.
type writing struct {
	columns  Record
	lists    map[string][]string
	problems []schema.Problem
}

func (w *writing) add(path, code string, params map[string]any) {
	if !w.reported(path) {
		w.problems = append(w.problems, schema.Problem{Path: path, Code: code, Params: params})
	}
}

func (w *writing) reported(path string) bool {
	return slices.ContainsFunc(w.problems, func(p schema.Problem) bool { return p.Path == path })
}

func (w *writing) err() error {
	if len(w.problems) == 0 {
		return nil
	}
	slices.SortStableFunc(w.problems, compareProblems)
	return &InvalidError{Problems: w.problems}
}

// input turns the values of a caller into those of a record; what no hook can use is set aside.
func (t *table) input(values Record, allowed ...string) (Record, *writing) {
	record, w := make(Record, len(values)), &writing{}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		value := values[name]
		switch field := t.def.Field(name); {
		case slices.Contains(allowed, name):
			record[name] = value
		case slices.Contains(schema.SystemColumns, name):
			w.add(name, schema.CodeReadOnly, nil)
		case field == nil:
			w.add(name, schema.CodeUnknown, nil)
		default:
			converted, problem := field.Convert(value)
			if problem != nil {
				w.problems = append(w.problems, *problem)
				continue
			}
			record[name] = converted
		}
	}
	return record, w
}

// encode checks the named values of a record and turns them into what is stored.
func (t *table) encode(record Record, names []string, w *writing) {
	w.columns, w.lists = make(Record, len(names)), map[string][]string{}
	for _, name := range names {
		field := t.def.Field(name)
		switch {
		case field == nil && slices.Contains(schema.SystemColumns, name):
			w.columns[name] = record[name]
		case field == nil:
			w.add(name, schema.CodeUnknown, nil)
		default:
			stored, problem := field.Check(record[name])
			switch {
			case problem != nil:
				w.add(name, problem.Code, problem.Params)
			case field.Type.IsList():
				w.lists[name] = stored.([]string)
			default:
				w.columns[name] = stored
			}
		}
	}
}

// checkNew is what a create checks of a record before it asks the database anything.
func (t *table) checkNew(record Record, w *writing) {
	t.encode(record, slices.Sorted(maps.Keys(record)), w)
	t.missing(record, w)
}

// missing reports the required fields a new record leaves to no default.
func (t *table) missing(record Record, w *writing) {
	for _, field := range t.def.Fields {
		if _, given := record[field.Name]; !given && field.Required && !field.HasDefault {
			w.add(field.Name, schema.CodeRequired, nil)
		}
	}
}

// recordID returns the id of a new record, and whether the caller chose it.
func recordID(values Record) (id string, given, valid bool) {
	value, set := values[columnID]
	if !set {
		return uuid.NewV7().String(), false, true
	}
	text, isText := value.(string)
	parsed, err := uuid.Parse(text)
	if !isText || err != nil || parsed.String() != text || parsed[6]>>4 != 7 || parsed[8]>>6 != 2 {
		return uuid.NewV7().String(), false, false
	}
	return text, true, true
}
