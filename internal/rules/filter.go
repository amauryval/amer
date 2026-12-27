package rules

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// maxFilterValues keeps a statement within what SQLite takes.
const maxFilterValues = 500

var filterParam = regexp.MustCompile(`^filter\[([^\[\]]*)\](?:\[([^\[\]]*)\])?$`)

// operator is what a filter may ask of a field.
type operator struct {
	needs  schema.Ability
	typed  *schema.Field // what types its values, nil for the field itself
	clause func(table string, field *schema.Field, values []any) []clause
}

var operators = map[string]operator{
	"eq":   {needs: schema.TakesEquality, clause: compared("=")},
	"ne":   {needs: schema.TakesEquality, clause: compared("IS NOT")},
	"lt":   {needs: schema.TakesOrder, clause: compared("<")},
	"lte":  {needs: schema.TakesOrder, clause: compared("<=")},
	"gt":   {needs: schema.TakesOrder, clause: compared(">")},
	"gte":  {needs: schema.TakesOrder, clause: compared(">=")},
	"in":   {needs: schema.TakesEquality, clause: among},
	"null": {needs: schema.TakesNull, typed: &schema.Field{Type: schema.Boolean}, clause: emptiness},
	"has":  {needs: schema.TakesHas, clause: holding},
}

func compared(comparison string) func(string, *schema.Field, []any) []clause {
	return func(_ string, field *schema.Field, values []any) []clause {
		clauses := make([]clause, len(values))
		for i, value := range values {
			clauses[i] = clause{sql: schema.Quote(field.Name) + " " + comparison + " ?", args: []any{value}}
		}
		return clauses
	}
}

func among(_ string, field *schema.Field, values []any) []clause {
	slices.SortFunc(values, func(a, b any) int { return cmp.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
	list, err := json.Marshal(values)
	if err != nil {
		return []clause{{sql: "0"}}
	}
	return []clause{{sql: schema.Quote(field.Name) + " IN (SELECT value FROM json_each(?))", args: []any{string(list)}}}
}

func emptiness(_ string, field *schema.Field, values []any) []clause {
	clauses := make([]clause, len(values))
	for i, value := range values {
		comparison := " IS NOT NULL"
		if value == int64(1) {
			comparison = " IS NULL"
		}
		clauses[i] = clause{sql: schema.Quote(field.Name) + comparison}
	}
	return clauses
}

func holding(table string, field *schema.Field, values []any) []clause {
	link := schema.Quote(schema.LinkTable(table, field.Name))
	clauses := make([]clause, len(values))
	for i, value := range values {
		clauses[i] = clause{
			sql:  schema.Quote(schema.ColumnID) + " IN (SELECT record FROM " + link + " WHERE target = ?)",
			args: []any{value},
		}
	}
	return clauses
}

// filter turns one parameter into its conditions, none when something is wrong with it.
func (v *View) filter(param string, texts []string, p *schema.Problems) []clause {
	parts := filterParam.FindStringSubmatch(param)
	if parts == nil {
		p.Unknown(param)
		return nil
	}
	field := v.byName[parts[1]]
	op, known := operators[cmp.Or(parts[2], "eq")]
	if field == nil || !known || !field.Can(op.needs) {
		p.Unknown(param)
		return nil
	}
	typed := cmp.Or(op.typed, field)
	values := make([]any, 0, len(texts))
	for _, text := range texts {
		value, problem := typed.Parse(text)
		if problem != nil {
			p.Add(param, problem.Code, problem.Params)
			return nil
		}
		values = append(values, value)
	}
	return op.clause(v.table, field, values)
}
