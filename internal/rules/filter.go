package rules

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/amauryval/amer/internal/schema"
)

// FoldFunction is the SQL function the storage gives every connection, which folds a text as Fold does.
// It is called by a read alone: no index nor stored expression holds it.
const FoldFunction = "amer_fold"

// Fold writes a text so that two differing by their capitals alone are equal.
func Fold(text string) string {
	return strings.Map(func(r rune) rune { return unicode.ToLower(unicode.ToUpper(r)) }, text)
}

// maxFilterValues keeps a statement within what SQLite takes.
const maxFilterValues = 500

var filterParam = regexp.MustCompile(`^filter\[([^\[\]]*)\](?:\[([^\[\]]*)\])?$`)

// operator is what a filter may ask of a field.
type operator struct {
	name   string
	needs  schema.Ability
	typed  *schema.Field                       // what types its values, nil for the field itself
	parse  func(string) (any, *schema.Problem) // reads a value no type of field does, nil otherwise
	clause func(table string, field *schema.Field, values []any) []clause
}

// The operators of a filter; OpEquals is that of a filter naming none.
const (
	OpEquals         = "eq"
	OpNotEquals      = "ne"
	OpLess           = "lt"
	OpLessOrEqual    = "lte"
	OpGreater        = "gt"
	OpGreaterOrEqual = "gte"
	OpAmong          = "in"
	OpNull           = "null"
	OpContains       = "contains"
	OpHas            = "has"
	OpBox            = "bbox"
)

var operators = []operator{
	{name: OpEquals, needs: schema.TakesEquality, clause: compared("=")},
	{name: OpNotEquals, needs: schema.TakesEquality, clause: compared("IS NOT")},
	{name: OpLess, needs: schema.TakesOrder, clause: compared("<")},
	{name: OpLessOrEqual, needs: schema.TakesOrder, clause: compared("<=")},
	{name: OpGreater, needs: schema.TakesOrder, clause: compared(">")},
	{name: OpGreaterOrEqual, needs: schema.TakesOrder, clause: compared(">=")},
	{name: OpAmong, needs: schema.TakesEquality, clause: among},
	{name: OpNull, needs: schema.TakesNull, typed: &schema.Field{Type: schema.Boolean}, clause: emptiness},
	{name: OpContains, needs: schema.TakesPart, typed: &schema.Field{Type: schema.Text}, clause: containing},
	{name: OpHas, needs: schema.TakesHas, typed: &schema.Field{Type: schema.Text}, clause: holding},
	{name: OpBox, needs: schema.TakesBox, parse: parseRectangle, clause: touching},
}

// Filter is one filter a field accepts: its parameter, what types its values, whether it names one
// among several, and whether it takes a rectangle instead.
type Filter struct {
	Param   string
	Value   *schema.Field
	Several bool
	Box     bool
}

// Filters lists the filters of a field; a name holding a bracket cannot be asked.
func Filters(field *schema.Field) []Filter {
	if strings.ContainsAny(field.Name, "[]") {
		return nil
	}
	var filters []Filter
	for _, op := range operators {
		if !field.Can(op.needs) {
			continue
		}
		param := "filter[" + field.Name + "]"
		if op.name != OpEquals {
			param += "[" + op.name + "]"
		}
		filters = append(filters, Filter{Param: param, Value: cmp.Or(op.typed, field), Several: op.name == OpAmong,
			Box: op.name == OpBox})
	}
	return filters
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

func containing(_ string, field *schema.Field, values []any) []clause {
	clauses := make([]clause, len(values))
	for i, value := range values {
		text, _ := value.(string)
		clauses[i] = clause{
			sql:  "instr(" + FoldFunction + "(" + schema.Quote(field.Name) + "), ?) > 0",
			args: []any{Fold(text)},
		}
	}
	return clauses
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

// RenameFilter writes a filter parameter with its field renamed; any other parameter is returned as
// it is.
func RenameFilter(param string, rename func(string) string) string {
	at := filterParam.FindStringSubmatchIndex(param)
	if at == nil {
		return param
	}
	return param[:at[2]] + rename(param[at[2]:at[3]]) + param[at[3]:]
}

// filter turns one parameter into its conditions, none when something is wrong with it.
func (v *View) filter(param string, texts []string, p *schema.Problems) []clause {
	asked, op, ok := condition(v.byName, param, texts, p)
	if !ok {
		return nil
	}
	return op.clause(v.table, asked.Field, asked.Values)
}

// condition reads one filter parameter, false when, noted, something is wrong with it.
func condition(byName map[string]*schema.Field, param string, texts []string,
	p *schema.Problems,
) (Condition, operator, bool) {
	parts := filterParam.FindStringSubmatch(param)
	if parts == nil {
		p.Unknown(param)
		return Condition{}, operator{}, false
	}
	field := byName[parts[1]]
	name := cmp.Or(parts[2], OpEquals)
	at := slices.IndexFunc(operators, func(op operator) bool { return op.name == name })
	if field == nil || at < 0 || !field.Can(operators[at].needs) {
		p.Unknown(param)
		return Condition{}, operator{}, false
	}
	op := operators[at]
	if op.name == OpBox && len(texts) > 1 {
		p.Add(param, schema.CodeDuplicate, nil)
		return Condition{}, op, false
	}
	parse := op.parse
	if parse == nil {
		parse = cmp.Or(op.typed, field).Parse
	}
	values := make([]any, 0, len(texts))
	for _, text := range texts {
		value, problem := parse(text)
		if problem != nil {
			p.Add(param, problem.Code, problem.Params)
			return Condition{}, op, false
		}
		values = append(values, value)
	}
	return Condition{Field: field, Operator: op.name, Values: values}, op, true
}
