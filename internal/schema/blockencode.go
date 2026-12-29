package schema

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Encode writes the block as the JSON DecodeBlock reads, former names of lists included.
func (b *Block) Encode() (string, error) {
	tables, functions := encodedRules(b.tables, b.functions)
	for _, rename := range b.ListRenames() {
		fields := tables[rename.Table]["fields"].(map[string]any)
		fields[rename.Name].(map[string]any)["was"] = rename.Was
	}
	said := map[string]any{"tables": tables, "functions": functions}
	if len(b.versions) > 0 {
		said["versions"] = b.versions
	}
	data, err := json.Marshal(said)
	if err != nil {
		return "", fmt.Errorf("write the block: %w", err)
	}
	return string(data), nil
}

// SaysFields reports whether the block says something of the fields of a table.
func (b *Block) SaysFields() bool {
	if b == nil {
		return false
	}
	for _, table := range b.tables {
		if table.fields != nil {
			return true
		}
	}
	return false
}

// Empty reports rules saying nothing.
func (r *Rules) Empty() bool {
	for _, access := range r.functions {
		if access != nil {
			return false
		}
	}
	return len(r.tables) == 0
}

// CheckRename refuses the rename of a table not there or a component's, and a name not free to take.
func CheckRename(in Instance, rename TableRename) error {
	if _, known := in.Tables[rename.From]; !known {
		return fmt.Errorf("rename: no table %q", rename.From)
	}
	if in.Component(rename.From) != "" {
		return &ComponentTableError{Table: rename.From}
	}
	c := &checker{}
	c.tableName(in, rename.To, rename.From)
	if err := c.first(); err != nil {
		return fmt.Errorf("rename %q to %q: %w", rename.From, strings.TrimSpace(rename.To), err)
	}
	return nil
}
