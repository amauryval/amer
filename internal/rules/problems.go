package rules

import (
	"cmp"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// sorted orders what is wrong with a request by parameter, as sent.
func sorted(p schema.Problems) []schema.Problem {
	slices.SortStableFunc(p, func(a, b schema.Problem) int { return cmp.Compare(a.Path, b.Path) })
	return p
}
