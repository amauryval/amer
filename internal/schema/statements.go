package schema

import (
	"slices"
	"strings"
)

type rename struct{ from, to string }

// statements writes the SQL of the change: one statement per change SQLite makes in place, the
// rebuild of the table otherwise.
func (p *plan) statements() ([]string, error) {
	if p.w.existing == nil {
		return append([]string{p.createTable(p.w.name)}, p.createIndexes(true)...), nil
	}
	if field := p.lostByOpaque(); field != "" {
		return nil, &UnsupportedError{Table: p.w.name, Field: field}
	}
	field := p.rebuildFor()
	switch {
	case field == "":
		return p.alterTable(), nil
	case p.w.existing.Opaque:
		return nil, &UnsupportedError{Table: p.w.name, Field: field}
	default:
		return p.rebuild(), nil
	}
}

// lostByOpaque names a field an opaque table would lose, "" when there is none.
func (p *plan) lostByOpaque() string {
	switch {
	case !p.w.existing.Opaque:
		return ""
	case len(p.w.dropped) > 0:
		return p.w.dropped[0].Name
	default:
		if removed := p.w.removed(); len(removed) > 0 {
			return removed[0]
		}
		return ""
	}
}

// touches reports a change of the columns or the indexes of an existing table.
func (p *plan) touches() bool {
	renames, circle := p.renames()
	return len(p.indexes.dropped) > 0 || len(p.w.removed()) > 0 || len(renames) > 0 || circle != "" ||
		p.rebuildFor() != "" || len(p.createIndexes(false)) > 0 ||
		slices.ContainsFunc(p.columns, func(c columnPlan) bool { return c.old == "" })
}

func definitionOf(c columnPlan) string {
	text := Quote(c.name)
	if c.declared != "" {
		text += " " + c.declared
	}
	if c.required {
		text += " NOT NULL"
	}
	if c.fallback != "" {
		text += " DEFAULT " + enclosed(c.fallback)
	}
	if c.references != "" {
		text += " REFERENCES " + Quote(c.references) + "(id)"
	}
	return text
}

// enclosed puts an expression in the parentheses a default asks for.
func enclosed(sql string) string {
	if wholeLiteral.MatchString(sql) {
		return sql
	}
	return "(" + sql + ")"
}

func (p *plan) systemColumns() []string {
	declared := []string{
		ColumnRowID + " INTEGER PRIMARY KEY",
		ColumnID + " TEXT NOT NULL UNIQUE",
		ColumnCreatedAt + " TEXT NOT NULL",
		ColumnUpdatedAt + " TEXT NOT NULL",
		ColumnVersion + " INTEGER NOT NULL",
	}
	if p.w.existing != nil {
		for i, name := range SystemColumns {
			if fallback := p.w.existing.column(name).Default; fallback != "" {
				declared[i] += " DEFAULT " + enclosed(fallback)
			}
		}
	}
	return declared
}

func (p *plan) createTable(name string) string {
	lines := p.systemColumns()
	for _, column := range p.columns {
		lines = append(lines, definitionOf(column))
	}
	return "CREATE TABLE " + Quote(name) + " (\n  " + strings.Join(lines, ",\n  ") + "\n)"
}

func (p *plan) rebuild() []string {
	temporary := "rebuild_of_" + p.w.name
	for p.in.Tables[temporary].Table != nil {
		temporary += "_"
	}
	names := slices.Clone(SystemColumns)
	values := slices.Clone(SystemColumns)
	for _, column := range p.columns {
		if column.source != "" {
			names = append(names, Quote(column.name))
			values = append(values, column.source)
		}
	}
	table := Quote(p.w.name)
	return append([]string{
		p.createTable(temporary),
		"INSERT INTO " + Quote(temporary) + " (" + strings.Join(names, ", ") + ")\nSELECT " +
			strings.Join(values, ", ") + "\nFROM " + table,
		"DROP TABLE " + table,
		"ALTER TABLE " + Quote(temporary) + " RENAME TO " + table,
	}, p.createIndexes(true)...)
}

// renames orders the renamed columns so that each takes a free name, or names one of a circle.
func (p *plan) renames() (ordered []rename, circle string) {
	var pending []rename
	taken := map[string]bool{}
	for _, column := range p.columns {
		if column.old == "" {
			continue
		}
		taken[strings.ToLower(column.old)] = true
		if column.old != column.name {
			pending = append(pending, rename{column.old, column.name})
		}
	}
	for len(pending) > 0 {
		i := slices.IndexFunc(pending, func(r rename) bool {
			return !taken[strings.ToLower(r.to)] || strings.EqualFold(r.from, r.to)
		})
		if i < 0 {
			return nil, pending[0].from
		}
		delete(taken, strings.ToLower(pending[i].from))
		taken[strings.ToLower(pending[i].to)] = true
		ordered = append(ordered, pending[i])
		pending = slices.Delete(pending, i, i+1)
	}
	return ordered, ""
}

func (p *plan) alterTable() []string {
	var statements []string
	alter := "ALTER TABLE " + Quote(p.w.name)
	for _, index := range p.indexes.dropped {
		statements = append(statements, "DROP INDEX "+Quote(index.Name))
	}
	removed := p.w.removed()
	for _, column := range p.w.existing.Columns {
		if slices.Contains(removed, column.Name) {
			statements = append(statements, alter+" DROP COLUMN "+Quote(column.Name))
		}
	}
	renames, _ := p.renames()
	for _, r := range renames {
		statements = append(statements, alter+" RENAME COLUMN "+Quote(r.from)+" TO "+Quote(r.to))
	}
	for _, column := range p.columns {
		if column.old != "" {
			continue
		}
		statements = append(statements, alter+" ADD COLUMN "+definitionOf(column))
		if column.source != "" {
			statements = append(statements,
				"UPDATE "+Quote(p.w.name)+" SET "+Quote(column.name)+" = "+column.source)
		}
	}
	return append(statements, p.createIndexes(false)...)
}
