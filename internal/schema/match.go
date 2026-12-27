package schema

// pair is one field wanted and the one in place it comes from, nil for a new field.
type pair struct {
	wanted FieldDefinition
	old    *FieldDefinition
	field  *Field
}

func (p *pair) renamed() bool {
	return p.old != nil && p.old.Name != p.wanted.Name
}

// retyped reports a change of what the field holds.
func (p *pair) retyped() bool {
	return p.old != nil && (p.old.Type != p.wanted.Type || p.old.Table != p.wanted.Table)
}

// listed reports a list made a relation, the only way in or out of a list.
func (p *pair) listed() bool {
	return p.old != nil && p.old.Type == Relations && p.wanted.Type == Relation
}

// listing reports a relation made a list.
func (p *pair) listing() bool {
	return p.old != nil && p.old.Type == Relation && p.wanted.Type == Relations
}

// match pairs the fields wanted with those in place, by their former name then by their name, and
// returns those left in place.
func match(c *checker, current, wanted []FieldDefinition) (pairs []*pair, dropped []FieldDefinition) {
	existing := map[string]*FieldDefinition{}
	for i := range current {
		existing[current[i].Name] = &current[i]
	}
	claimed := map[string]bool{}
	for _, field := range wanted {
		p := &pair{wanted: field}
		if field.Was != "" {
			path := "fields." + field.Name + ".was"
			switch {
			case existing[field.Was] == nil:
				c.add(path, CodeUnknown, nil)
			case claimed[field.Was]:
				c.add(path, CodeDuplicate, nil)
			default:
				p.old, claimed[field.Was] = existing[field.Was], true
			}
		}
		pairs = append(pairs, p)
	}
	for _, p := range pairs {
		if name := p.wanted.Name; p.wanted.Was == "" && !claimed[name] && existing[name] != nil {
			p.old, claimed[name] = existing[name], true
		}
	}
	for _, field := range current {
		// A column of an unserved kind is left alone, named or not.
		if !claimed[field.Name] && field.Type != "" {
			dropped = append(dropped, field)
		}
	}
	return pairs, dropped
}
