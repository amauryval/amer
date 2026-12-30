package rules

import (
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// key is one column the records are sorted by.
type key struct {
	field      *schema.Field
	descending bool
}

// Sortable reports whether the records can be sorted on the field.
func Sortable(field *schema.Field) bool {
	return field.Can(schema.TakesEquality)
}

// order reads a sort, ending with the id, which settles what is equal.
func (v *View) order(texts []string, p *schema.Problems) []key {
	byID := key{field: v.byName[schema.ColumnID], descending: true}
	if len(texts) == 0 {
		return []key{byID}
	}
	keys := sortKeys(v.byName, texts[0], p)
	// Nothing after the id may tell two records apart.
	if at := slices.IndexFunc(keys, func(k key) bool { return k.field == byID.field }); at >= 0 {
		return keys[:at+1]
	}
	return append(keys, byID)
}

// sortKeys reads the columns a sort names, each once.
func sortKeys(byName map[string]*schema.Field, text string, p *schema.Problems) []key {
	var keys []key
	for _, part := range strings.Split(text, ",") {
		name, descending := strings.CutPrefix(part, "-")
		field := byName[name]
		if field == nil || !Sortable(field) {
			p.Unknown(ParamSort)
			continue
		}
		if !slices.ContainsFunc(keys, func(k key) bool { return k.field == field }) {
			keys = append(keys, key{field: field, descending: descending})
		}
	}
	return keys
}

func orderBy(keys []key) string {
	columns := make([]string, len(keys))
	for i, k := range keys {
		columns[i] = schema.Quote(k.field.Name)
		if k.descending {
			columns[i] += " DESC"
		}
	}
	return " ORDER BY " + strings.Join(columns, ", ")
}

// after keeps the records sorted behind the one holding these values, an empty one being the lowest.
func after(keys []key, values []any) clause {
	column, value := schema.Quote(keys[0].field.Name), values[0]
	first := beyond(keys[0], value)
	if len(keys) == 1 {
		return first
	}
	rest := after(keys[1:], values[1:])
	behind := clause{
		sql:  "(" + first.sql + " OR (" + column + " IS ? AND " + rest.sql + "))",
		args: slices.Concat(first.args, []any{value}, rest.args),
	}
	return every(append(bound(keys[0], value), behind))
}

// bound says nothing more, but lets an index start where the page does; none when empty values follow.
func bound(k key, value any) []clause {
	comparison := " >= ?"
	if k.descending {
		comparison = " <= ?"
	}
	if value == nil || k.descending && !k.field.Required {
		return nil
	}
	return []clause{{sql: schema.Quote(k.field.Name) + comparison, args: []any{value}}}
}

// beyond keeps the records whose one column is sorted behind a value.
func beyond(k key, value any) clause {
	column := schema.Quote(k.field.Name)
	switch {
	case value == nil && k.descending:
		return clause{sql: "0"}
	case value == nil:
		return clause{sql: column + " IS NOT NULL"}
	case !k.descending:
		return clause{sql: column + " > ?", args: []any{value}}
	case k.field.Required:
		return clause{sql: column + " < ?", args: []any{value}}
	default:
		return clause{sql: "(" + column + " < ? OR " + column + " IS NULL)", args: []any{value}}
	}
}
