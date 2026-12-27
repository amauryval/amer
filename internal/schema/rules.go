package schema

import (
	"maps"
	"slices"
)

// Rules is what the blocks of the migrations say, merged in their order.
type Rules struct {
	tables    map[string]tableBlock
	functions map[string]*functionBlock
}

// NewRules returns rules saying nothing.
func NewRules() *Rules {
	return &Rules{tables: map[string]tableBlock{}, functions: map[string]*functionBlock{}}
}

// Drop forgets all that was said of the tables a migration dropped.
func (r *Rules) Drop(tables ...string) {
	for _, name := range tables {
		delete(r.tables, name)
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
		r.tables[name] = merged
	}
	for name, said := range block.functions {
		r.functions[name] = said
	}
}

func (t tableBlock) says() bool {
	return t.fields != nil && t.fields.fields != nil ||
		t.api != nil && t.api.api ||
		t.public != nil && t.public.public != nil
}

// Described names the fields the rules describe of a table.
func (r *Rules) Described(table string) []string {
	if said := r.tables[table].fields; said != nil {
		return slices.Collect(maps.Keys(said.fields))
	}
	return nil
}
