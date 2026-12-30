package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Definition is a table as the administration reads and writes it.
type Definition struct {
	Was     string            `json:"was,omitempty"` // the former name of a table renamed
	Fields  []FieldDefinition `json:"fields"`
	Indexes []IndexDefinition `json:"indexes"`
	API     bool              `json:"api"`
	Public  *PublicDefinition `json:"public"`
	// Roles is what each role may do: read or write.
	Roles    map[string]Right `json:"roles"`
	Realtime bool             `json:"realtime"`
}

// FieldDefinition is one field of a definition; Was is the former name of a field renamed.
type FieldDefinition struct {
	Name     string   `json:"name"`
	Was      string   `json:"was,omitempty"`
	Type     Type     `json:"type"`
	Required bool     `json:"required,omitempty"`
	Unique   bool     `json:"unique,omitempty"`
	Default  any      `json:"default,omitempty"`
	Pattern  string   `json:"pattern,omitempty"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	Values   []any    `json:"values,omitempty"`
	Table    string   `json:"table,omitempty"`
	OnDelete OnDelete `json:"on_delete,omitempty"`
	Accept   []string `json:"accept,omitempty"`
	Shape    Shape    `json:"shape,omitempty"`
	SRID     *float64 `json:"srid,omitempty"`
}

// IndexDefinition is one index of a table, over one or several fields.
type IndexDefinition struct {
	Fields []string `json:"fields"`
	Unique bool     `json:"unique,omitempty"`
}

// PublicDefinition is what a visitor may read of a table.
type PublicDefinition struct {
	Fields []string       `json:"fields"`
	Where  map[string]any `json:"where"`
}

// DecodeDefinition reads a definition; unknown keys and trailing data are refused.
func DecodeDefinition(data []byte) (*Definition, error) {
	definition := &Definition{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(definition); err != nil {
		return nil, fmt.Errorf("invalid definition: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("invalid definition: data after the JSON value")
	}
	return definition, nil
}
