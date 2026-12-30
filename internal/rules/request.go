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
	AsUser    = "user"
	AsVisitor = "visitor"
)

// The parameters of a read.
const (
	ParamCursor  = "cursor"
	ParamFields  = "fields" // of the tiles alone: what their objects carry
	ParamInclude = "include"
	ParamLimit   = "limit"
	ParamSort    = "sort"
	// Of a list alone: the words looked for, and the texts they are looked for in.
	ParamSearch   = "search"
	ParamSearchIn = "search_in"
)

// The limits of a request: the records of a page, and the writes of a batch.
const (
	DefaultLimit   = 50
	MaxLimit       = 200
	MaxBoxLimit    = 2000 // of a list filtered by rectangle
	MaxBatchWrites = 100
)

// asked is a request sorted by parameter.
type asked struct {
	single  map[string][]string // the parameters given once, by name
	filters map[string][]string
}

// split reads the parameters: those named are given once, the others are filters or unknown.
func split(params url.Values, p *schema.Problems, filtering bool, named ...string) asked {
	a := asked{single: map[string][]string{}, filters: map[string][]string{}}
	for _, name := range slices.Sorted(maps.Keys(params)) {
		values := params[name]
		switch {
		case slices.Contains(named, name):
			if len(values) > 1 {
				p.Add(name, schema.CodeDuplicate, nil)
			}
			a.single[name] = values[:1]
		case filtering:
			a.filters[name] = values
		default:
			p.Unknown(name)
		}
	}
	if as := a.single[ParamAs]; len(as) > 0 && !slices.Contains([]string{AsAdmin, AsUser, AsVisitor}, as[0]) {
		p.Unknown(ParamAs)
	}
	return a
}

func (v *View) filters(asked map[string][]string, p *schema.Problems) []clause {
	var clauses []clause
	eachFilter(asked, p, func(name string, texts []string) {
		clauses = append(clauses, v.filter(name, texts, p)...)
	})
	sortClauses(clauses)
	return clauses
}

// eachFilter visits the filters by parameter, up to the most values a request holds.
func eachFilter(asked map[string][]string, p *schema.Problems, visit func(name string, texts []string)) {
	count := 0
	for _, name := range slices.Sorted(maps.Keys(asked)) {
		if count += len(asked[name]); count > maxFilterValues {
			p.Add(name, schema.CodeMax, map[string]any{"max": maxFilterValues})
			return
		}
		visit(name, asked[name])
	}
}

func limit(texts []string, most int64, p *schema.Problems) int {
	if len(texts) == 0 {
		return DefaultLimit
	}
	// Out of range, the number parsed is the furthest one of its sign.
	n, err := strconv.ParseInt(texts[0], 10, 64)
	switch {
	case err != nil && !errors.Is(err, strconv.ErrRange):
		p.Add(ParamLimit, schema.CodeType, map[string]any{"type": string(schema.Integer)})
	case n < 1:
		p.Add(ParamLimit, schema.CodeMin, map[string]any{"min": 1})
	case n > most:
		p.Add(ParamLimit, schema.CodeMax, map[string]any{"max": int(most)})
	}
	return int(n)
}
