package schema

import (
	"maps"
	"slices"
)

// field checks one field and adds it to the table wanted.
func (w *wantedTable) field(c *checker, in Instance, p *pair) error {
	given, path := p.wanted, "fields."+p.wanted.Name
	if p.old != nil {
		if err := w.supported(p); err != nil {
			return err
		}
		if p.old.Type == "" {
			w.keep(p)
			return nil
		}
	}
	if _, known := kinds[given.Type]; !known || given.Type == "" {
		types := slices.DeleteFunc(slices.Sorted(maps.Keys(kinds)), func(t Type) bool { return t == "" })
		c.add(path+".type", CodeValues, map[string]any{"values": types})
		return nil
	}
	field := &Field{Name: given.Name, Type: given.Type, Required: given.Required, Unique: given.Unique,
		HasDefault: given.Default != nil}
	w.table.add(field)
	w.rules(c, in, path, field, given)
	described := describeField(field)
	described.Was = given.Was
	if given.Default != nil {
		described.Default = canonical(field, given.Default)
	}
	w.fallback(c, path, p, field, described.Default)
	p.wanted, p.field = described, field
	described.Was = ""
	w.definition.Fields = append(w.definition.Fields, described)
	return nil
}

// keep leaves a column of an unserved kind as it is.
func (w *wantedTable) keep(p *pair) {
	p.wanted, p.field = *p.old, w.existing.Table.Field(p.old.Name)
	w.table.add(p.field)
	w.definition.Fields = append(w.definition.Fields, *p.old)
}

// supported refuses what the engine does not carry over.
func (w *wantedTable) supported(p *pair) error {
	old, given := p.old, p.wanted
	unserved := old.Type == "" && (p.renamed() || given.Type != "" || given.Required != old.Required ||
		given.Unique != old.Unique || !sameJSON(given.Default, old.Default))
	list := given.Type != old.Type && !p.listed() && !p.listing() &&
		(old.Type.IsList() || given.Type.IsList())
	if unserved || list || p.unconvertible() || old.Type.HoldsFiles() != given.Type.HoldsFiles() {
		return &UnsupportedError{Table: w.name, Field: old.Name}
	}
	return nil
}

func (w *wantedTable) rules(c *checker, in Instance, path string, field *Field, given FieldDefinition) {
	targets := kinds[given.Type].takes&takesTarget != 0
	switch {
	case targets && given.Table == "":
		c.add(path+".table", CodeRequired, nil)
		return
	case targets:
		if _, known := in.Tables[given.Table]; !known && given.Table != w.name {
			c.add(path+".table", CodeUnknown, nil)
		}
	}
	c.rule(path, constrain(field, said(given)))
	if given.Type.IsList() && (given.Required || given.Unique || given.Default != nil) {
		c.add(path, CodeUnknown, nil)
	}
	if given.Type == Geometry && given.Unique {
		c.add(path+".unique", CodeUnknown, nil)
	}
	if given.Type == Geometry && given.Default != nil {
		c.add(path+".default", CodeUnknown, nil)
	}
}

// fallback checks the default, and what a required field added to a table needs.
func (w *wantedTable) fallback(c *checker, path string, p *pair, field *Field, value any) {
	kept := p.old != nil && p.old.Type == field.Type && sameJSON(value, p.old.Default)
	if _, readable := literal(field.Type, value); value != nil && !field.Type.IsList() && field.Type != Geometry && (readable || !kept) {
		if _, problem := field.Check(value); problem != nil {
			c.add(path+".default", problem.Code, problem.Params)
		} else if field.Type.IsReference() && !kept {
			c.add(path+".default", CodeUnknown, nil)
		}
	}
	if w.existing == nil || p.old != nil || !field.Required {
		return
	}
	if field.Type.IsReference() || field.Type == Geometry {
		c.add(path+".required", CodeRequired, nil)
	} else if value == nil {
		c.add(path+".default", CodeRequired, nil)
	}
}

func said(given FieldDefinition) fieldBlock {
	said := fieldBlock{typ: given.Type, min: given.Min, max: given.Max, values: given.Values,
		accept: given.Accept, srid: given.SRID}
	if given.Shape != "" {
		said.shape = &given.Shape
	}
	if given.Pattern != "" {
		said.pattern = &given.Pattern
	}
	if given.Table != "" {
		said.target = &given.Table
	}
	if given.OnDelete != "" {
		said.onDelete = &given.OnDelete
	}
	return said
}
