package rules

import "github.com/amauryval/amer/internal/schema"

// Who is who reads or writes: a visitor, or a user. The zero value is a visitor, and reads as a user
// holding no role.
type Who struct {
	ID            string // the user's identifier at the provider, "" for a visitor
	Administrator bool
	Roles         []string // as the provider names them
}

// SignedIn reports whether they are a user, not a visitor.
func (w Who) SignedIn() bool {
	return w.ID != ""
}

// whole reports whether they read every field of every record of the table.
func (w Who) whole(table *schema.Table) bool {
	return w.Administrator || table.API && table.RightOf(w.Roles) != ""
}

// Writes reports whether who creates, changes and deletes the records of the table.
func Writes(who Who, table *schema.Table) bool {
	return who.Administrator || table.API && table.RightOf(who.Roles) == schema.RightWrite
}
