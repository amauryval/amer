package rules

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// Follows reports whether who may follow the changes of the table, and whether they read it whole.
func Follows(s *schema.Schema, name string, who Who) (may, whole bool) {
	table := s.Tables[name]
	switch {
	case table == nil:
		return false, false
	case who.Administrator:
		return true, true
	}
	open, whole := reads(table, who)
	may = open && table.Realtime
	return may, may && whole
}

// VisitorSees reports whether a visitor sees something of the table change when a record goes from
// before to after, as read; before is nil on create, after on delete.
func VisitorSees(table *schema.Table, before, after map[string]any) bool {
	if table == nil || !table.API || table.Public == nil {
		return false
	}
	was, is := isPublic(table.Public, before), isPublic(table.Public, after)
	if !was || !is {
		return was != is
	}
	return !SameValue(before[schema.ColumnID], after[schema.ColumnID]) ||
		slices.ContainsFunc(table.Public.Fields, func(name string) bool {
			return !SameValue(before[name], after[name])
		})
}

// isPublic is publicWhere told of a record as read, whose values are compared in stored form.
func isPublic(public *schema.Public, record map[string]any) bool {
	if record == nil {
		return false
	}
	for column, wanted := range public.Where {
		if !SameValue(stored(record[column]), wanted) {
			return false
		}
	}
	return true
}

// stored turns a boolean as read into the integer kept; the other values of a condition are read as kept.
func stored(value any) any {
	switch value {
	case false:
		return int64(0)
	case true:
		return int64(1)
	default:
		return value
	}
}

// SameValue reports whether two values of a record are the same.
func SameValue(a, b any) bool {
	switch v := a.(type) {
	case []byte:
		other, ok := b.([]byte)
		return ok && bytes.Equal(v, other)
	case json.RawMessage:
		other, ok := b.(json.RawMessage)
		return ok && bytes.Equal(v, other)
	case []string:
		other, ok := b.([]string)
		return ok && slices.Equal(v, other)
	}
	switch b.(type) {
	case []byte, json.RawMessage, []string:
		return false
	}
	return a == b
}
