package rules

import (
	"cmp"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// problems gathers all that is wrong with a request, its paths being the parameters as sent.
type problems []schema.Problem

func (p *problems) add(path, code string, params map[string]any) {
	if !slices.ContainsFunc(*p, func(known schema.Problem) bool { return known.Path == path && known.Code == code }) {
		*p = append(*p, schema.Problem{Path: path, Code: code, Params: params})
	}
}

func (p *problems) unknown(path string) {
	p.add(path, schema.CodeUnknown, nil)
}

func (p *problems) sorted() []schema.Problem {
	slices.SortStableFunc(*p, func(a, b schema.Problem) int { return cmp.Compare(a.Path, b.Path) })
	return *p
}
