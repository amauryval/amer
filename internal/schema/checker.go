package schema

import (
	"errors"
	"fmt"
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

// rule reports what a rule refuses.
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

// tableName checks the name a table takes; former is its name in place, "" for a new table.
func (c *checker) tableName(in Instance, name, former string) {
	c.name("name", name, in.reserved())
	for other := range in.Tables {
		if other != former && strings.EqualFold(other, name) {
			c.add("name", CodeUnique, nil)
		}
	}
}

// first is the first problem noted as an error, nil when there is none.
func (c *checker) first() error {
	if len(c.problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s: %s", c.problems[0].Path, c.problems[0].Code)
}
