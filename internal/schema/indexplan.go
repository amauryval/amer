package schema

import (
	"fmt"
	"slices"
	"strings"
)

// wantedIndex is one index the table must have, with the path its problems are told under.
type wantedIndex struct {
	unique  bool
	columns []string
	path    string
	name    string // of the one in place, "" for a new one
	present bool
}

type indexPlan struct {
	wanted  []*wantedIndex
	dropped []Index
}

// add asks for an index, once whatever asks for it.
func (x *indexPlan) add(unique bool, path string, columns ...string) {
	if x.find(unique, columns) == nil {
		x.wanted = append(x.wanted, &wantedIndex{unique: unique, columns: columns, path: path})
	}
}

func (x *indexPlan) find(unique bool, columns []string) *wantedIndex {
	for _, index := range x.wanted {
		if index.unique == unique && slices.Equal(index.columns, columns) {
			return index
		}
	}
	return nil
}

func (p *plan) planIndexes() indexPlan {
	var out indexPlan
	for _, column := range p.columns {
		if p.unique(column) {
			out.add(true, "fields."+column.name, column.name)
		}
	}
	for i, index := range p.w.definition.Indexes {
		out.add(index.Unique, fmt.Sprintf("indexes.%d", i), index.Fields...)
	}
	if p.w.existing != nil {
		for _, index := range p.w.existing.Indexes {
			p.matchIndex(&out, index)
		}
	}
	return out
}

// unique reports a column the definition wants unique, or one it leaves out that already is.
func (p *plan) unique(column columnPlan) bool {
	i := slices.IndexFunc(p.w.definition.Fields, func(f FieldDefinition) bool { return f.Name == column.name })
	if i >= 0 {
		return p.w.definition.Fields[i].Unique
	}
	return p.w.existing != nil && p.w.existing.column(column.old).Unique
}

// matchIndex keeps an index in place or marks it to be dropped.
func (p *plan) matchIndex(out *indexPlan, index Index) {
	if !index.Declared && slices.Equal(index.Columns, []string{ColumnID}) {
		return
	}
	columns, lost := p.renamed(index.Columns)
	// A unique written on a system column is part of the table.
	if !index.Declared && len(columns) == 1 && slices.Contains(SystemColumns, columns[0]) {
		out.add(index.Unique, "", columns...)
	}
	found := out.find(index.Unique, columns)
	// Whatever its order or collation, a unique over one column is the unique of its field.
	matches := plainIndex(index) || wholeIndex(index) && index.Unique && len(columns) == 1
	switch {
	case !lost && matches && found != nil:
		found.present = true
		if index.Declared {
			found.name = index.Name
		}
	case lost || matches:
		out.dropped = append(out.dropped, index)
	}
}

// renamed gives the columns of an index their new names, and tells whether one is dropped.
func (p *plan) renamed(columns []string) (names []string, lost bool) {
	for _, column := range columns {
		i := slices.IndexFunc(p.columns, func(c columnPlan) bool { return c.old != "" && c.old == column })
		switch {
		case i >= 0:
			names = append(names, p.columns[i].name)
		case column == "" || slices.Contains(SystemColumns, column):
			names = append(names, column)
		default:
			names, lost = append(names, ""), true
		}
	}
	return names, lost
}

// createIndexes writes the indexes chosen, naming those that have no name yet.
func (p *plan) createIndexes(all bool) []string {
	taken := map[string]bool{}
	for name, existing := range p.in.Tables {
		taken[strings.ToLower(name)] = true
		for _, index := range existing.Indexes {
			taken[strings.ToLower(index.Name)] = true
		}
	}
	var statements []string
	for _, index := range p.indexes.wanted {
		if !all && index.present {
			continue
		}
		name := index.name
		if name == "" {
			name = freeName(taken, p.w.name, index)
		}
		statements = append(statements, createIndex(name, p.w.name, index.unique, index.columns))
	}
	return statements
}

func createIndex(name, table string, unique bool, columns []string) string {
	kind, quoted := "INDEX", make([]string, len(columns))
	if unique {
		kind = "UNIQUE INDEX"
	}
	for i, column := range columns {
		quoted[i] = Quote(column)
	}
	return fmt.Sprintf("CREATE %s %s ON %s (%s)", kind, Quote(name), Quote(table), strings.Join(quoted, ", "))
}

func freeName(taken map[string]bool, table string, index *wantedIndex) string {
	suffix := "_idx"
	if index.unique {
		suffix = "_key"
	}
	base := table + "_" + strings.Join(index.columns, "_") + suffix
	name := base
	for i := 2; taken[strings.ToLower(name)]; i++ {
		name = fmt.Sprintf("%s_%d", base, i)
	}
	taken[strings.ToLower(name)] = true
	return name
}
