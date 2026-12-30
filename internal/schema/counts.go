package schema

import (
	"fmt"
	"slices"
	"strings"
)

// lost counts, by field, the records a change takes a value from.
func (p *plan) lost() map[string]string {
	lost := map[string]string{}
	table := Quote(p.w.name)
	for _, field := range p.w.dropped {
		lost[field.Name] = "SELECT count(*) FROM " + table + " WHERE " + Quote(field.Name) + " IS NOT NULL"
		if field.Type.IsList() {
			lost[field.Name] = "SELECT count(DISTINCT record) FROM " + Quote(LinkTable(p.w.name, field.Name))
		}
	}
	for _, pair := range p.w.pairs {
		if !pair.retyped() && !pair.listed() {
			continue
		}
		name := pair.wanted.Name
		switch {
		case pair.listed():
			link := Quote(LinkTable(p.w.name, pair.old.Name))
			own := "FROM " + link + " WHERE record = " + table + ".id"
			lost[name] = fmt.Sprintf("SELECT count(*) FROM %s WHERE (SELECT count(*) %s) > 1 OR "+
				"(EXISTS (SELECT 1 %s) AND %s IS NULL)", table, own, own, p.column(name).source)
		case pair.listing():
			lost[name] = fmt.Sprintf("SELECT count(*) FROM %[1]s WHERE %[2]s IS NOT NULL AND %[2]s NOT IN (SELECT id FROM %[3]s)",
				table, Quote(pair.old.Name), Quote(pair.field.Target))
		case pair.old.Type.IsList():
			lost[name] = "SELECT count(DISTINCT record) FROM " + Quote(LinkTable(p.w.name, pair.old.Name)) +
				" WHERE target NOT IN (SELECT id FROM " + Quote(pair.field.Target) + ")"
		default:
			lost[name] = fmt.Sprintf("SELECT count(*) FROM %s WHERE %s IS NOT NULL AND (%s) IS NULL",
				table, Quote(pair.old.Name), p.column(name).source)
		}
	}
	return lost
}

func (p *plan) column(name string) columnPlan {
	i := slices.IndexFunc(p.columns, func(c columnPlan) bool { return c.name == name })
	if i < 0 {
		return columnPlan{}
	}
	return p.columns[i]
}

func (p *plan) checks() []Check {
	var checks []Check
	table := Quote(p.w.name)
	for _, pair := range p.w.pairs {
		if pair.old == nil || pair.old.Type == "" {
			continue
		}
		if check, tightened := p.acceptCheck(pair); tightened {
			checks = append(checks, check)
		}
		if pair.field.Type.IsList() {
			continue
		}
		path, value := "fields."+pair.wanted.Name, p.column(pair.wanted.Name).value()
		changed := pair.retyped() || pair.listed()
		if pair.field.Required && (changed || !pair.old.Required) {
			checks = append(checks, Check{Path: path, Code: CodeRequired,
				Query: "SELECT count(*) FROM " + table + " WHERE (" + value + ") IS NULL"})
		}
		if pair.old.Type == Geometry && pair.field.Type == Geometry && pair.old.Shape != pair.wanted.Shape {
			checks = append(checks, shapeCheck(pair.field, path, table, value))
		}
		if probe := probe(pair, changed); probe != nil {
			checks = append(checks, Check{Path: path, Probe: probe,
				Query: "SELECT v FROM (SELECT " + value + " AS v FROM " + table + ") WHERE v IS NOT NULL"})
		}
	}
	return append(checks, p.uniqueChecks()...)
}

// probe holds the constraints of a field its values have not been checked against.
func probe(p *pair, changed bool) *Field {
	old, wanted := p.old, p.wanted
	probe := &Field{Name: wanted.Name, Type: p.field.Type}
	if changed || old.Pattern != wanted.Pattern {
		probe.Pattern, probe.pattern = p.field.Pattern, p.field.pattern
	}
	if changed || !sameJSON(old.Min, wanted.Min) {
		probe.Min = p.field.Min
	}
	if changed || !sameJSON(old.Max, wanted.Max) {
		probe.Max = p.field.Max
	}
	if changed || !sameJSON(old.Values, wanted.Values) {
		probe.Values = p.field.Values
	}
	if probe.pattern == nil && probe.Min == nil && probe.Max == nil && probe.Values == nil {
		return nil
	}
	return probe
}

// uniqueChecks looks at the uniques that are new or cover a value that changes.
func (p *plan) uniqueChecks() []Check {
	var checks []Check
	for _, index := range p.indexes.wanted {
		changes := slices.ContainsFunc(p.w.pairs, func(pair *pair) bool {
			return (pair.retyped() || pair.listed()) && slices.Contains(index.columns, pair.wanted.Name)
		})
		if !index.unique || index.present && !changes {
			continue
		}
		var values, names []string
		for i, name := range index.columns {
			value := Quote(name)
			if !slices.Contains(SystemColumns, name) {
				value = p.column(name).value()
			}
			alias := fmt.Sprintf("c%d", i)
			values, names = append(values, value+" AS "+alias), append(names, alias)
		}
		checks = append(checks, Check{Path: index.path, Code: CodeUnique, Query: fmt.Sprintf(
			"SELECT coalesce(sum(n), 0) FROM (SELECT count(*) AS n FROM (SELECT %s FROM %s) WHERE %s "+
				"IS NOT NULL GROUP BY %s HAVING n > 1)", strings.Join(values, ", "), Quote(p.w.name),
			strings.Join(names, " IS NOT NULL AND "), strings.Join(names, ", "))})
	}
	return checks
}
