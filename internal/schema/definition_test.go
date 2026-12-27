package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DecodeDefinition(t *testing.T) {
	cases := []struct {
		name    string
		data    string
		want    *Definition
		wantErr string
	}{
		{name: "a full definition is read", data: `{"fields":[{"name":"title","type":"text","required":true}],` +
			`"indexes":[{"fields":["title"],"unique":true}],"api":true,"public":{"fields":["title"],"where":{"title":"x"}}}`,
			want: &Definition{
				Fields:  []FieldDefinition{{Name: "title", Type: Text, Required: true}},
				Indexes: []IndexDefinition{{Fields: []string{"title"}, Unique: true}},
				API:     true,
				Public:  &PublicDefinition{Fields: []string{"title"}, Where: map[string]any{"title": "x"}},
			}},
		{name: "an empty list of fields is accepted", data: `{"fields":[]}`,
			want: &Definition{Fields: []FieldDefinition{}}},
		{name: "absent fields are read as none", data: `{}`, want: &Definition{}},
		{name: "null fields are read as none", data: `{"fields":null}`, want: &Definition{}},
		{name: "an unknown key of the definition is refused", data: `{"fields":[],"colour":1}`,
			wantErr: "unknown field"},
		{name: "an unknown key of a field is refused", data: `{"fields":[{"name":"t","type":"text","colour":"red"}]}`,
			wantErr: "unknown field"},
		{name: "a second JSON value is refused", data: `{"fields":[]} {}`, wantErr: "data after the JSON value"},
		{name: "trailing text is refused", data: `{"fields":[]} x`, wantErr: "data after the JSON value"},
		{name: "invalid JSON is refused", data: `{"fields":`, wantErr: "invalid definition"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := DecodeDefinition([]byte(c.data))
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}
