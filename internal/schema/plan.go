package schema

import (
	"fmt"
	"slices"
	"strings"
)

// columnPlan is one column of the table wanted. old is its name in place and source its value
// there, both "" for a column made from nothing.
type columnPlan struct {
	name, declared, fallback, references, old, source string
	required                                          bool
}

// value is what the column holds once the change is applied.
func (c columnPlan) value() string {
	switch {
	case c.source != "":
		return c.source
	case c.fallback != "":
		return c.fallback
	default:
		return sqlNull
	}
}

// plan is how the table wanted is reached from the one in place.
type plan struct {
	in      Instance
	w       *wantedTable
	columns []columnPlan
	indexes indexPlan
}

func newPlan(in Instance, w *wantedTable) *plan {
	p := &plan{in: in, w: w}
	p.columns = p.planColumns()
	p.indexes = p.planIndexes()
	return p
}

func (p *plan) planColumns() []columnPlan {
	var columns []columnPlan
	if p.w.existing != nil {
		removed := p.w.removed()
		for _, column := range p.w.existing.Columns {
			if slices.Contains(SystemColumns, column.Name) || slices.Contains(removed, column.Name) {
				continue
			}
			columns = append(columns, p.carried(column))
		}
	}
	for _, pair := range p.w.pairs {
		switch {
		case pair.listed():
			columns = append(columns, p.fromList(pair))
		case pair.old == nil && pair.wanted.Type != Relations:
			columns = append(columns, newColumn(pair, pair.wanted.Name))
		}
	}
	return columns
}

func newColumn(p *pair, name string) columnPlan {
	c := columnPlan{name: name, declared: kinds[p.field.Type].column, required: p.field.Required,
		references: p.field.Target}
	if stored, ok := literal(p.field.Type, p.wanted.Default); ok {
		c.fallback = sqlLiteral(stored)
	}
	return c
}

func (p *plan) carried(column Column) columnPlan {
	old := Quote(column.Name)
	kept := columnPlan{name: column.Name, declared: column.Declared, required: column.NotNull,
		fallback: column.Default, references: column.References, old: column.Name, source: old}
	i := slices.IndexFunc(p.w.pairs, func(pair *pair) bool { return pair.old != nil && pair.old.Name == column.Name })
	if i < 0 || p.w.pairs[i].old.Type == "" {
		return kept
	}
	pair := p.w.pairs[i]
	c := newColumn(pair, pair.wanted.Name)
	c.old, c.source = column.Name, old
	if !pair.retyped() && sameJSON(pair.wanted.Default, pair.old.Default) {
		c.fallback = column.Default
	}
	if pair.retyped() {
		c.source = converted(pair.old.Type, pair.field.Type, old, pair.field.Target)
	}
	return c
}

// fromList makes a relation of the first record of a list.
func (p *plan) fromList(pair *pair) columnPlan {
	c := newColumn(pair, pair.wanted.Name)
	first := fmt.Sprintf("(SELECT target FROM %s WHERE record = %s.id ORDER BY position LIMIT 1)",
		Quote(LinkTable(p.w.name, pair.old.Name)), Quote(p.w.name))
	c.source = first
	if pair.old.Table != pair.field.Target {
		c.source = converted(Relation, Relation, first, pair.field.Target)
	}
	return c
}

// rebuildFor names the field SQLite cannot change in one statement, "" when there is none.
func (p *plan) rebuildFor() string {
	for _, pair := range p.w.pairs {
		switch {
		case pair.listed() && (pair.field.Required || pair.wanted.Default != nil):
			return pair.wanted.Name
		case pair.old == nil || pair.listed() || pair.listing() || pair.old.Type == Relations:
			continue
		case pair.retyped() || pair.old.Required != pair.wanted.Required ||
			!sameJSON(pair.old.Default, pair.wanted.Default):
			return pair.old.Name
		}
	}
	for _, index := range p.indexes.dropped {
		if !index.Declared {
			return strings.Join(index.Columns, ", ")
		}
	}
	if _, cycle := p.renames(); cycle != "" {
		return cycle
	}
	return ""
}
