package rules

import (
	"cmp"
	"encoding/json"
	"slices"
)

// clause is one condition of SQL and its arguments.
type clause struct {
	sql  string
	args []any
}

// canonical is the same text for the same condition, whatever the order it was asked in.
func (c clause) canonical() string {
	args, err := json.Marshal(c.args)
	if err != nil {
		return c.sql
	}
	return c.sql + string(args)
}

func sortClauses(clauses []clause) {
	slices.SortFunc(clauses, func(a, b clause) int { return cmp.Compare(a.canonical(), b.canonical()) })
}

// every is true when all the conditions are.
func every(clauses []clause) clause {
	return joined(clauses, " AND ", "1")
}

// some is true when one of the conditions is.
func some(clauses []clause) clause {
	return joined(clauses, " OR ", "0")
}

// joined joins conditions as a balanced tree, SQLite limiting the depth of an expression.
func joined(clauses []clause, operator, none string) clause {
	switch len(clauses) {
	case 0:
		return clause{sql: none}
	case 1:
		return clauses[0]
	}
	half := len(clauses) / 2
	left, right := joined(clauses[:half], operator, none), joined(clauses[half:], operator, none)
	return clause{sql: "(" + left.sql + operator + right.sql + ")", args: slices.Concat(left.args, right.args)}
}
