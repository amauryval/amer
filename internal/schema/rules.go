package schema

import (
	"maps"
	"slices"
	"strings"
)

// Rules is what blocks say, merged in their order.
type Rules struct {
	tables    map[string]tableBlock
	functions map[string]*FunctionAccess
}

// NewRules returns rules saying nothing.
func NewRules() *Rules {
	return &Rules{tables: map[string]tableBlock{}, functions: map[string]*FunctionAccess{}}
}

// Drop forgets all that was said of the tables a change or a file dropped.
func (r *Rules) Drop(tables ...string) {
	for _, name := range tables {
		delete(r.tables, name)
	}
}

// Rename gives a table renamed all that was said of it, and of the fields pointing at it.
func (r *Rules) Rename(rename TableRename) {
	for _, said := range r.tables {
		if said.fields == nil {
			continue
		}
		for name, field := range said.fields.fields {
			if field.target != nil && strings.EqualFold(*field.target, rename.From) {
				field.target = &rename.To
				said.fields.fields[name] = field
			}
		}
	}
	if said, known := r.tables[rename.From]; known {
		delete(r.tables, rename.From)
		r.tables[rename.To] = said
	}
}

// Apply adds what one block says: each key of a table replaces the earlier one.
func (r *Rules) Apply(block *Block) {
	if block == nil {
		return
	}
	for name, said := range block.tables {
		merged := r.tables[name]
		if said.fields != nil {
			merged.fields = said.fields
		}
		if said.api != nil {
			merged.api = said.api
		}
		if said.public != nil {
			merged.public = said.public
		}
		if said.roles != nil {
			merged.roles = said.roles
		}
		if said.realtime != nil {
			merged.realtime = said.realtime
		}
		if said.allows != nil {
			merged.allows = said.allows
		}
		r.tables[name] = merged
	}
	for name, said := range block.functions {
		r.functions[name] = said
	}
}

// Merged returns these rules with those of over applied on them; neither is changed.
func (r *Rules) Merged(over *Rules) *Rules {
	merged := NewRules()
	merged.Apply(&Block{tables: r.tables, functions: r.functions})
	merged.Apply(&Block{tables: over.tables, functions: over.functions})
	return merged
}

func (t tableBlock) says() bool {
	return t.fields != nil && t.fields.fields != nil ||
		t.api != nil && t.api.api ||
		t.public != nil && t.public.public != nil ||
		t.roles != nil && len(t.roles.roles) > 0 ||
		t.realtime != nil && t.realtime.realtime ||
		t.allows != nil && t.allows.allows != nil
}

// Described names the fields the rules describe of a table.
func (r *Rules) Described(table string) []string {
	if said := r.tables[table].fields; said != nil {
		return slices.Collect(maps.Keys(said.fields))
	}
	return nil
}
