package store

import (
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// exposed names what a visitor may read: the tables, and their fields as table.field.
func exposed(current *schema.Schema, rename *schema.TableRename) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(current.Tables)) {
		table := current.Tables[name]
		if !table.API || table.Public == nil {
			continue
		}
		if rename != nil && name == rename.From {
			name = rename.To
		}
		names = append(names, name)
		for _, field := range table.Public.Fields {
			names = append(names, name+"."+field)
		}
	}
	return names
}

// newlyOpened names what after exposes and before did not, and the tables whose public filter changed
// or went; a table renamed keeps what it exposed.
func newlyOpened(before, after *schema.Schema, rename *schema.TableRename) []string {
	was := exposed(before, rename)
	opened := []string{}
	for _, name := range exposed(after, nil) {
		if !slices.Contains(was, name) {
			opened = append(opened, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(before.Tables)) {
		former := before.Tables[name]
		if rename != nil && name == rename.From {
			name = rename.To
		}
		if current := after.Tables[name]; refiltered(former, current) && !slices.Contains(opened, name) {
			opened = append(opened, name)
		}
	}
	return opened
}

// refiltered reports a table still public whose filter is not the one it had.
func refiltered(before, after *schema.Table) bool {
	if after == nil || !before.API || !after.API || before.Public == nil || after.Public == nil ||
		len(before.Public.Where) == 0 {
		return false
	}
	was, errWas := written(before.Public.Where)
	is, errIs := written(after.Public.Where)
	return errWas != nil || errIs != nil || was != is
}
