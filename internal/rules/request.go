package rules

import (
	"errors"
	"maps"
	"net/url"
	"slices"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
)

// The values of the as parameter.
const (
	ParamAs   = "as"
	AsAdmin   = "admin"
	AsVisitor = "visitor"
)

const (
	paramCursor  = "cursor"
	paramInclude = "include"
	paramLimit   = "limit"
	paramSort    = "sort"

	defaultLimit = 50
	maxLimit     = 200
)

// asked is a request sorted by parameter.
type asked struct {
	single  map[string][]string // the parameters given once, by name
	filters map[string][]string
}

// split reads the parameters: those named are given once, the others are filters or unknown.
func split(params url.Values, p *problems, filtering bool, named ...string) asked {
	a := asked{single: map[string][]string{}, filters: map[string][]string{}}
	for _, name := range slices.Sorted(maps.Keys(params)) {
		values := params[name]
		switch {
		case slices.Contains(named, name):
			if len(values) > 1 {
				p.add(name, schema.CodeDuplicate, nil)
			}
			a.single[name] = values[:1]
		case filtering:
			a.filters[name] = values
		default:
			p.unknown(name)
		}
	}
	if as := a.single[ParamAs]; len(as) > 0 && as[0] != AsAdmin && as[0] != AsVisitor {
		p.unknown(ParamAs)
	}
	return a
}

func (v *View) filters(asked map[string][]string, p *problems) []clause {
	var clauses []clause
	count := 0
	for _, name := range slices.Sorted(maps.Keys(asked)) {
		if count += len(asked[name]); count > maxFilterValues {
			p.add(name, schema.CodeMax, map[string]any{"max": maxFilterValues})
			break
		}
		clauses = append(clauses, v.filter(name, asked[name], p)...)
	}
	sortClauses(clauses)
	return clauses
}

func limit(texts []string, p *problems) int {
	if len(texts) == 0 {
		return defaultLimit
	}
	// Out of range, the number parsed is the furthest one of its sign.
	n, err := strconv.ParseInt(texts[0], 10, 64)
	switch {
	case err != nil && !errors.Is(err, strconv.ErrRange):
		p.add(paramLimit, schema.CodeType, map[string]any{"type": string(schema.Integer)})
	case n < 1:
		p.add(paramLimit, schema.CodeMin, map[string]any{"min": 1})
	case n > maxLimit:
		p.add(paramLimit, schema.CodeMax, map[string]any{"max": maxLimit})
	}
	return int(n)
}
