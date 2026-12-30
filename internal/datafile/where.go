package datafile

import (
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

var comparisons = map[string]string{
	rules.OpEquals: "=", rules.OpNotEquals: "IS DISTINCT FROM", rules.OpLess: "<", rules.OpLessOrEqual: "<=",
	rules.OpGreater: ">", rules.OpGreaterOrEqual: ">=",
}

// where writes the conditions asked, their values bound.
func (q *question) where(conditions []rules.Condition, alias map[string]string) string {
	var all []string
	for _, condition := range conditions {
		all = append(all, q.condition(condition, alias[condition.Field.Name])...)
	}
	if len(all) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(all, " AND ")
}

func (q *question) condition(asked rules.Condition, column string) []string {
	placeholder := placeholderOf(asked.Field.Type)
	if asked.Operator == rules.OpAmong {
		marks := make([]string, len(asked.Values))
		for i, value := range asked.Values {
			marks[i] = placeholder
			q.args = append(q.args, bound(value, asked.Field.Type))
		}
		return []string{column + " IN (" + strings.Join(marks, ", ") + ")"}
	}
	all := make([]string, len(asked.Values))
	for i, value := range asked.Values {
		switch asked.Operator {
		case rules.OpNull:
			all[i] = column + " IS NOT NULL"
			if value == int64(1) {
				all[i] = column + " IS NULL"
			}
		case rules.OpContains:
			// Folded as rules.Fold does: upper then lower, one character for one.
			text, _ := value.(string)
			all[i] = "contains(lower(upper(" + column + ")), ?)"
			q.args = append(q.args, rules.Fold(strings.ToValidUTF8(text, "\uFFFD")))
		case rules.OpBox:
			box, _ := value.(rules.Rectangle)
			all[i] = "ST_XMax(" + column + ") >= ? AND ST_XMin(" + column + ") <= ? AND ST_YMax(" + column +
				") >= ? AND ST_YMin(" + column + ") <= ?"
			q.args = append(q.args, box.XMin, box.XMax, box.YMin, box.YMax)
		default:
			all[i] = column + " " + comparisons[asked.Operator] + " " + placeholder
			q.args = append(q.args, bound(value, asked.Field.Type))
		}
	}
	return all
}

func placeholderOf(typ schema.Type) string {
	switch typ {
	case schema.Date:
		return "CAST(? AS DATE)"
	case schema.Instant:
		return "CAST(CAST(? AS TIMESTAMPTZ) AS TIMESTAMP)"
	default:
		return "?"
	}
}

// bound is a value as DuckDB takes it.
func bound(value any, typ schema.Type) any {
	switch v := value.(type) {
	case string:
		return strings.ToValidUTF8(v, "\uFFFD")
	case int64:
		if typ == schema.Boolean {
			return v == 1
		}
	}
	return value
}
