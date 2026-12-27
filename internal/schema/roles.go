package schema

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// Right is what a table lets the holders of a role do.
type Right string

// The rights: write includes read.
const (
	RightRead  Right = "read"
	RightWrite Right = "write"
)

const maxRoleName = 100

// RightOf is the widest right the table gives to one of the roles, "" when none. Names are compared
// whatever the case.
func (t *Table) RightOf(roles []string) Right {
	var right Right
	for name, given := range t.Roles {
		held := slices.ContainsFunc(roles, func(role string) bool { return strings.EqualFold(role, name) })
		if held && right != RightWrite {
			right = given
		}
	}
	return right
}

// RoleNames are the roles the tables name, each once whatever the case, sorted.
func (s *Schema) RoleNames() []string {
	named := map[string]string{}
	for _, table := range slices.Sorted(maps.Keys(s.Tables)) {
		for _, role := range slices.Sorted(maps.Keys(s.Tables[table].Roles)) {
			if _, known := named[strings.ToLower(role)]; !known {
				named[strings.ToLower(role)] = role
			}
		}
	}
	return slices.Sorted(maps.Values(named))
}

// TablesNaming are the tables whose rules name the role, by name.
func (s *Schema) TablesNaming(role string) []string {
	var tables []string
	for _, name := range slices.Sorted(maps.Keys(s.Tables)) {
		if s.Tables[name].RightOf([]string{role}) != "" {
			tables = append(tables, name)
		}
	}
	return tables
}

// checkRoles notes what is wrong with the roles of a table; adminRole, "" for none, may not be named.
func checkRoles(c *checker, roles map[string]Right, adminRole string) {
	named := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(roles)) {
		path, lower := "roles."+name, strings.ToLower(name)
		switch {
		case strings.TrimSpace(name) == "":
			c.add(path, CodeRequired, nil)
		case utf8.RuneCountInString(name) > maxRoleName:
			c.add(path, CodeMax, map[string]any{"max": maxRoleName})
		case named[lower]:
			c.add(path, CodeDuplicate, nil)
		case strings.EqualFold(name, adminRole):
			c.add(path, CodeReadOnly, nil)
		case roles[name] != RightRead && roles[name] != RightWrite:
			c.add(path, CodeValues, map[string]any{"values": []Right{RightRead, RightWrite}})
		}
		named[lower] = true
	}
}
