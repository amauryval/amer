package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Existing_Definition_Fields(t *testing.T) {
	cases := []struct {
		name      string
		column    Column
		wantField FieldDefinition
	}{
		{name: "a unique column is described as unique", column: Column{Name: "code", Declared: "TEXT", Unique: true},
			wantField: FieldDefinition{Name: "code", Type: Text, Unique: true}},
		{name: "a NOT NULL column is described as required", column: Column{Name: "code", Declared: "TEXT", NotNull: true},
			wantField: FieldDefinition{Name: "code", Type: Text, Required: true}},
		{name: "a plain column is described as its type alone", column: Column{Name: "code", Declared: "TEXT"},
			wantField: FieldDefinition{Name: "code", Type: Text}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, map[string][]Column{"items": {c.column}})
			definition := in.Tables["items"].Definition()
			require.Len(t, definition.Fields, 1)
			assert.Equal(t, c.wantField, definition.Fields[0])
		})
	}
}
