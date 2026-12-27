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

// every joins conditions as a balanced tree, SQLite limiting the depth of an expression.
func every(clauses []clause) clause {
	switch len(clauses) {
	case 0:
		return clause{sql: "1"}
	case 1:
		return clauses[0]
	}
	half := len(clauses) / 2
	left, right := every(clauses[:half]), every(clauses[half:])
	return clause{sql: "(" + left.sql + " AND " + right.sql + ")", args: slices.Concat(left.args, right.args)}
}
