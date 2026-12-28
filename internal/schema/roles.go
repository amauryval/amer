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

// RoleNames are the roles the tables and the functions name, and those given besides, each once
// whatever the case, sorted.
func (s *Schema) RoleNames(besides ...string) []string {
	named := map[string]string{}
	add := func(roles []string) {
		for _, role := range roles {
			if _, known := named[strings.ToLower(role)]; !known {
				named[strings.ToLower(role)] = role
			}
		}
	}
	for _, table := range slices.Sorted(maps.Keys(s.Tables)) {
		add(slices.Sorted(maps.Keys(s.Tables[table].Roles)))
	}
	for _, function := range slices.Sorted(maps.Keys(s.Functions)) {
		add(s.Functions[function].Roles)
	}
	add(besides)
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

// FunctionsNaming are the functions opened to the role by its name, by name.
func (s *Schema) FunctionsNaming(role string) []string {
	var functions []string
	for _, name := range slices.Sorted(maps.Keys(s.Functions)) {
		if slices.ContainsFunc(s.Functions[name].Roles, func(r string) bool { return strings.EqualFold(r, role) }) {
			functions = append(functions, name)
		}
	}
	return functions
}

// checkRoles notes what is wrong with the roles of a table; adminRole, "" for none, may not be named.
func checkRoles(c *checker, roles map[string]Right, adminRole string) {
	named := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(roles)) {
		if c.roleName(named, name, adminRole) && roles[name] != RightRead && roles[name] != RightWrite {
			c.add("roles."+name, CodeValues, map[string]any{"values": []Right{RightRead, RightWrite}})
		}
	}
}

// checkRoleList notes what is wrong with the roles listed for a function.
func checkRoleList(c *checker, roles []string, adminRole string) {
	named := map[string]bool{}
	for _, name := range slices.Sorted(slices.Values(roles)) {
		c.roleName(named, name, adminRole)
	}
}

// roleName notes what is wrong with the name of a role, after those named, and reports whether
// nothing is.
func (c *checker) roleName(named map[string]bool, name, adminRole string) bool {
	path, lower := "roles."+name, strings.ToLower(name)
	duplicate := named[lower]
	named[lower] = true
	switch {
	case strings.TrimSpace(name) == "":
		c.add(path, CodeRequired, nil)
	case utf8.RuneCountInString(name) > maxRoleName:
		c.add(path, CodeMax, map[string]any{"max": maxRoleName})
	case duplicate:
		c.add(path, CodeDuplicate, nil)
	case strings.EqualFold(name, adminRole):
		c.add(path, CodeReadOnly, nil)
	default:
		return true
	}
	return false
}
