package schema

import "slices"

// Problems gathers all that is wrong with a request, each path and code once.
type Problems []Problem

// Add notes a problem.
func (p *Problems) Add(path, code string, params map[string]any) {
	if !slices.ContainsFunc(*p, func(known Problem) bool { return known.Path == path && known.Code == code }) {
		*p = append(*p, Problem{Path: path, Code: code, Params: params})
	}
}

// Unknown notes what does not exist for the caller.
func (p *Problems) Unknown(path string) {
	p.Add(path, CodeUnknown, nil)
}
