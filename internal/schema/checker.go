package schema

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

const maxName = 60

var definedName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// checker gathers all that is wrong with a definition, by path.
type checker struct{ problems []Problem }

func (c *checker) add(path, code string, params map[string]any) {
	c.problems = append(c.problems, Problem{Path: path, Code: code, Params: params})
}

// rule reports what a rule of the migrations refuses.
func (c *checker) rule(path string, err error) {
	var refused *ruleError
	if !errors.As(err, &refused) {
		return
	}
	if refused.property != "" {
		path += "." + refused.property
	}
	c.add(path, refused.code, refused.params)
}

// name checks a name given to a new table or field.
func (c *checker) name(path, name string, reserved []string) {
	lower := strings.ToLower(name)
	switch {
	case !definedName.MatchString(name):
		c.add(path, CodePattern, map[string]any{"pattern": definedName.String()})
	case len(name) > maxName:
		c.add(path, CodeMax, map[string]any{"max": maxName})
	case slices.Contains(SystemColumns, lower) ||
		slices.ContainsFunc(reserved, func(prefix string) bool { return strings.HasPrefix(lower, prefix) }):
		c.add(path, CodeReadOnly, nil)
	}
}
