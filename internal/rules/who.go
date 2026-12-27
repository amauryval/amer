package rules

import "github.com/amauryval/amer/internal/schema"

// Who is who reads or writes: the administrator, or the holder of roles. The zero value is a
// visitor, and reads as a user holding none.
type Who struct {
	Administrator bool
	Roles         []string
}

// whole reports whether they read every field of every record of the table.
func (w Who) whole(table *schema.Table) bool {
	return w.Administrator || table.API && table.RightOf(w.Roles) != ""
}

// Writes reports whether they create, change and delete the records of the table.
func (w Who) Writes(table *schema.Table) bool {
	return w.Administrator || table.API && table.RightOf(w.Roles) == schema.RightWrite
}
