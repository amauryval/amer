package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_ReadBack(t *testing.T) {
	cases := []struct {
		name  string
		block string
		edits []func(*Definition)
		read  func(t *testing.T, block, text string) any
		want  any
	}{
		{name: "a pattern holding the end of a comment reads back as written",
			edits: []func(*Definition){editField("title", func(f *FieldDefinition) { f.Pattern = "a*/b" })},
			read: func(t *testing.T, block, text string) any {
				return setupSchema(t, setupItemsColumns(), blockBody(text)).Tables["items"].Field("title").Pattern
			},
			want: "a*/b"},
		{name: "a public withdrawn reads back as none",
			block: `{"tables":{"items":{"public":{"fields":["title"]}}}}`,
			edits: []func(*Definition){func(d *Definition) { d.Public = nil }},
			read: func(t *testing.T, block, text string) any {
				return setupSchema(t, setupItemsColumns(), block, blockBody(text)).Tables["items"].Public
			},
			want: (*Public)(nil)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block := c.block
			if block == "" {
				block = `{}`
			}
			in := setupInstance(t, setupItemsColumns(), block)
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			assert.Equal(t, c.want, c.read(t, block, m.Text))
		})
	}
}
