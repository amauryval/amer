package schema

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// wantedTable is a definition checked: the table it would be, and written one way.
type wantedTable struct {
	name       string
	existing   *Existing
	pairs      []*pair
	dropped    []FieldDefinition
	table      *Table
	definition Definition
}

// checkWanted holds a definition against the instance; a change the engine cannot make is an error.
func checkWanted(c *checker, in Instance, name string, given *Definition) (*wantedTable, error) {
	w := &wantedTable{name: name, table: &Table{Name: name, byName: map[string]*Field{}}}
	var current []FieldDefinition
	if existing, ok := in.Tables[name]; ok {
		w.existing, current = &existing, existing.Definition().Fields
	} else {
		c.name("name", name, in.reserved())
		for other := range in.Tables {
			if strings.EqualFold(other, name) {
				c.add("name", CodeUnique, nil)
			}
		}
	}
	w.pairs, w.dropped = match(c, current, given.Fields)
	w.definition = Definition{Fields: []FieldDefinition{}, Indexes: []IndexDefinition{}, API: given.API}
	names := map[string]bool{}
	for _, p := range w.pairs {
		path, lower := "fields."+p.wanted.Name, strings.ToLower(p.wanted.Name)
		if names[lower] {
			c.add(path, CodeDuplicate, nil)
			continue
		}
		names[lower] = true
		if p.old == nil || p.renamed() {
			c.name(path, p.wanted.Name, nil)
		}
		if err := w.field(c, in, p); err != nil {
			return nil, err
		}
	}
	w.claimLinks(c, in)
	w.indexes(c, given.Indexes)
	w.public(c, given.Public)
	return w, nil
}

// removed names the columns the change takes away.
func (w *wantedTable) removed() []string {
	var names []string
	for _, field := range w.dropped {
		if field.Type != Relations {
			names = append(names, field.Name)
		}
	}
	for _, p := range w.pairs {
		if p.listing() {
			names = append(names, p.old.Name)
		}
	}
	return names
}

func (w *wantedTable) claimLinks(c *checker, in Instance) {
	links := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(in.Tables)) {
		if name != w.name {
			_ = claimLinks(links, in.Tables[name].Table)
		}
	}
	for _, field := range w.table.Fields {
		if field.Type == Relations && links[strings.ToLower(LinkTable(w.name, field.Name))] {
			c.add("fields."+field.Name, CodeUnique, nil)
		}
	}
}

func (w *wantedTable) indexes(c *checker, given []IndexDefinition) {
	seen := map[string]bool{}
	for i, index := range given {
		path := fmt.Sprintf("indexes.%d", i)
		if len(index.Fields) == 0 {
			c.add(path, CodeRequired, nil)
			continue
		}
		for _, name := range index.Fields {
			field := w.table.Field(name)
			if !slices.Contains(SystemColumns, name) && (field == nil || field.Type == Relations) {
				c.add(path, CodeUnknown, nil)
			}
		}
		key := fmt.Sprintf("%t %q", index.Unique, index.Fields)
		single := index.Unique && len(index.Fields) == 1 && !slices.Contains(SystemColumns, index.Fields[0])
		if seen[key] || single || len(slices.Compact(slices.Sorted(slices.Values(index.Fields)))) != len(index.Fields) {
			c.add(path, CodeDuplicate, nil)
		}
		seen[key] = true
		w.definition.Indexes = append(w.definition.Indexes, index)
	}
}

func (w *wantedTable) public(c *checker, given *PublicDefinition) {
	if given == nil {
		return
	}
	public := &PublicDefinition{Fields: append([]string{}, given.Fields...), Where: map[string]any{}}
	for _, name := range public.Fields {
		if err := listed(w.table, name); err != nil {
			c.rule("public.fields."+name, err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(given.Where)) {
		stored, err := condition(w.table, name, given.Where[name])
		if err != nil {
			c.rule("public.where."+name, err)
			continue
		}
		public.Where[name] = w.table.Field(name).Serve(stored)
	}
	w.definition.Public = public
}
