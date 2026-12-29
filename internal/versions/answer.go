package versions

import (
	"cmp"
	"errors"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// record writes a record under the served names, the fields left out removed.
func (t table) record(real store.Record) store.Record {
	if real == nil {
		return nil
	}
	served := make(store.Record, len(real))
	for name, value := range real {
		if as, ok := t.served[name]; ok {
			served[as] = value
		}
	}
	return served
}

func (t table) records(real []store.Record) []store.Record {
	served := make([]store.Record, len(real))
	for i, record := range real {
		served[i] = t.record(record)
	}
	return served
}

// includedRecords writes each included record under the names of its own table; the files have no
// version.
func (n Names) includedRecords(real store.Included) store.Included {
	if real == nil {
		return nil
	}
	served := store.Included{}
	for name, records := range real {
		if name == schema.FilesTable {
			served[name] = records
			continue
		}
		t, as, ok := n.of(name)
		if !ok {
			continue
		}
		served[as] = make(map[string]store.Record, len(records))
		for id, record := range records {
			served[as][id] = t.record(record)
		}
	}
	return served
}

// readFailure names the parameters of a refused read as they were asked.
func (t table) readFailure(err error) error {
	var invalid *store.InvalidError
	if !errors.As(err, &invalid) {
		return err
	}
	return renamed(invalid.Problems, func(path string) string {
		if asked, ok := cutUnknown(path); ok {
			return asked
		}
		return rules.RenameFilter(path, t.servedField)
	}, nil)
}

// writeFailure names what a refused write tells of by the version's names; a hook's refusal is
// passed as it is.
func (n Names) writeFailure(t table, err error) error {
	var invalid *store.InvalidError
	var conflict *store.ConflictError
	var referenced *store.ReferencedError
	switch {
	case errors.As(err, &invalid):
		return renamed(invalid.Problems, t.servedField, func(params map[string]any) map[string]any {
			return n.problemParams(t, params)
		})
	case errors.As(err, &conflict):
		return n.conflict(t, conflict)
	case errors.As(err, &referenced):
		return n.referenced(referenced)
	default:
		return err
	}
}

func renamed(problems []schema.Problem, path func(string) string,
	params func(map[string]any) map[string]any,
) error {
	served := slices.Clone(problems)
	for i := range served {
		served[i].Path = path(served[i].Path)
		if params != nil {
			served[i].Params = params(served[i].Params)
		}
	}
	slices.SortStableFunc(served, func(a, b schema.Problem) int { return cmp.Compare(a.Path, b.Path) })
	return &store.InvalidError{Problems: served}
}

// problemParams renames the table and the fields a problem names.
func (n Names) problemParams(t table, params map[string]any) map[string]any {
	named, isTable := params["table"].(string)
	fields, areFields := params["fields"].([]string)
	if !isTable && !areFields {
		return params
	}
	served := make(map[string]any, len(params))
	for name, value := range params {
		served[name] = value
	}
	if isTable {
		served["table"] = n.tableName(named)
	}
	if areFields {
		names := make([]string, len(fields))
		for i, field := range fields {
			names[i] = t.servedField(field)
		}
		served["fields"] = names
	}
	return served
}

// conflict gives the current record under the names of its table, nothing of a table not served.
func (n Names) conflict(written table, conflict *store.ConflictError) error {
	current, of := conflict.Current, written
	if other := conflict.Table(); other != "" && other != written.real {
		t, _, served := n.of(other)
		if as, _ := n.content.Serving(other); !served || !as.Allowing(schema.OpRead) {
			current = nil
		}
		of = t
	}
	return &store.ConflictError{Current: of.record(current)}
}

func (n Names) referenced(referenced *store.ReferencedError) error {
	served := *referenced
	if t, name, ok := n.of(referenced.Table); ok {
		served.Table, served.Field = name, t.servedField(referenced.Field)
	}
	return &served
}
