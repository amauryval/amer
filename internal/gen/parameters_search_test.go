package gen

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_searchParameters(t *testing.T) {
	cases := []struct {
		name   string
		fields []*schema.Field
		want   string
	}{
		{name: "a table with texts", fields: []*schema.Field{{Name: "title", Type: schema.Text},
			{Name: "n", Type: schema.Integer}, {Name: "body", Type: schema.Text}},
			want: `[{"name":"search","in":"query","schema":{"type":"string"}},` +
				`{"name":"search_in","in":"query","schema":{"type":"array","items":{"type":"string","enum":["title","body"]}},` +
				`"style":"form","explode":false}]`},
		{name: "a table without text", fields: []*schema.Field{{Name: "n", Type: schema.Integer}}, want: "null"},
		{name: "the identifier is not searched", fields: []*schema.Field{{Name: "id", Type: schema.Text}}, want: "null"},
		{name: "a name with a comma is not searched", fields: []*schema.Field{{Name: "a,b", Type: schema.Text}}, want: "null"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := json.Marshal(searchParameters(c.fields))
			require.NoError(t, err)
			if c.want == "null" {
				assert.Equal(t, "null", string(got))
				return
			}
			assert.JSONEq(t, c.want, string(got))
		})
	}
}
