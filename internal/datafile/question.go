package datafile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// A question reads the columns once, typed, under names of its own c0, c1…, so that no name of the
// file is met again: the filters and the sort are written on them. r numbers the rows in the order of
// the file, for what a sort leaves equal.

type question struct {
	query string
	args  []any
}

func (p *profile) question(path string, fields []*schema.Field, listing rules.Listing, offset int64) question {
	alias := map[string]string{}
	types := make([]schema.Type, len(fields))
	for i, field := range fields {
		types[i] = field.Type
	}
	kinds, values := p.read(types)
	typed, given := make([]string, len(fields)), make([]string, len(fields))
	for i, field := range fields {
		name := fmt.Sprintf("c%d", i)
		alias[field.Name] = name
		typed[i], given[i] = values[i]+" AS "+name, shown(name, field.Type)
	}
	numbered := false
	if len(listing.Sort) > 0 {
		row := "row_number() OVER ()"
		// A column of the file may bear the name of the number DuckDB gives.
		taken := slices.ContainsFunc(p.columns, func(c column) bool { return strings.EqualFold(c.name, rowNumber) })
		if numbered = p.csv == nil && !taken; numbered {
			row = rowNumber
		}
		typed = append(typed, row+" AS r")
	}
	var q question
	q.query = "WITH source AS (SELECT " + strings.Join(typed, ", ") + " FROM " + p.from(path, numbered, kinds) + ") SELECT " +
		strings.Join(given, ", ") + " FROM source" + q.where(listing.Conditions, alias) +
		orderBy(listing.Sort, alias) + " LIMIT ? OFFSET ?"
	q.args = append(q.args, listing.Limit+1, offset)
	return q
}

// orderBy sorts as the records are, an empty value being the lowest; none keeps the order of the file.
func orderBy(sorted []rules.Order, alias map[string]string) string {
	if len(sorted) == 0 {
		return ""
	}
	columns := make([]string, 0, len(sorted)+1)
	for _, order := range sorted {
		direction := " ASC NULLS FIRST"
		if order.Descending {
			direction = " DESC NULLS LAST"
		}
		columns = append(columns, alias[order.Field.Name]+direction)
	}
	return " ORDER BY " + strings.Join(append(columns, "r"), ", ")
}
