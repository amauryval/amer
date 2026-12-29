package schema

import (
	"maps"
	"slices"
)

// The operations a version may allow on a table it serves.
const (
	OpRead   = "read"
	OpCreate = "create"
	OpUpdate = "update"
	OpDelete = "delete"
)

// Operations are all of them, in the order they are kept in.
func Operations() []string {
	return []string{OpRead, OpCreate, OpUpdate, OpDelete}
}

// Allowing reports an operation allowed on the table served.
func (t VersionTable) Allowing(operation string) bool {
	return t.Allows == nil || slices.Contains(t.Allows, operation)
}

// Allowing reports an operation allowed on the table, as a contract gives it.
func (t *Table) Allowing(operation string) bool {
	return t.Allows == nil || slices.Contains(t.Allows, operation)
}

// MainReads reports whether the main API lets the table of that name be read; one it does not
// serve is left to its rights.
func (s *Schema) MainReads(name string) bool {
	table := s.Tables[name]
	return table == nil || !table.API || table.Allowing(OpRead)
}

// Restricts reports a table the main API does not allow everything on.
func (s *Schema) Restricts() bool {
	for _, table := range s.Tables {
		if table.API && len(allowedOn(table)) < len(Operations()) {
			return true
		}
	}
	return false
}

func allowedOn(table *Table) []string {
	if table.Allows == nil {
		return Operations()
	}
	return slices.Clone(table.Allows)
}

// orderedOperations keeps the known operations given, once each, in their order.
func orderedOperations(given []string) []string {
	return slices.DeleteFunc(Operations(), func(operation string) bool {
		return !slices.Contains(given, operation)
	})
}

// allowTables sets what the main API allows on the tables named; one left out stays as it is.
func allowTables(in Instance, given map[string][]string) (*Effect, []Problem, error) {
	c := &checker{}
	said := map[string]tableBlock{}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		path := "allows." + name
		existing, known := in.Tables[name]
		if !known {
			c.add(path, CodeUnknown, nil)
			continue
		}
		c.allows(path, given[name])
		allowed := orderedOperations(given[name])
		if slices.Equal(allowed, allowedOn(existing.Table)) {
			continue
		}
		if len(allowed) == len(Operations()) {
			allowed = nil
		}
		said[name] = tableBlock{allows: &entry{allows: allowed}}
	}
	switch {
	case len(c.problems) > 0:
		return nil, c.problems, nil
	case len(said) == 0:
		return &Effect{}, nil, nil
	default:
		return &Effect{Block: &Block{tables: said}}, nil, nil
	}
}

// AllowAll has the tables that say nothing allow everything, as a content kept before could.
func AllowAll(tables []VersionTable) {
	for i := range tables {
		if tables[i].Allows == nil {
			tables[i].Allows = Operations()
		}
	}
}

func orderAllows(tables []VersionTable) {
	for i := range tables {
		tables[i].Allows = orderedOperations(tables[i].Allows)
	}
}

// allows notes what is wrong with the operations allowed on a table.
func (c *checker) allows(path string, given []string) {
	seen := map[string]bool{}
	for _, operation := range given {
		switch {
		case !slices.Contains(Operations(), operation):
			c.add(path, CodeValues, map[string]any{"values": Operations()})
		case seen[operation]:
			c.add(path, CodeDuplicate, nil)
		}
		seen[operation] = true
	}
	if len(given) == 0 {
		c.add(path, CodeRequired, nil)
	}
}
