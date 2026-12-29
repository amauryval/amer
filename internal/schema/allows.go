package schema

import "slices"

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
		tables[i].Allows = slices.DeleteFunc(Operations(), func(operation string) bool {
			return !slices.Contains(tables[i].Allows, operation)
		})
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
