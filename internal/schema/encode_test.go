package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Rules_Encode(t *testing.T) {
	cases := []struct {
		name  string
		block string
		want  string
	}{
		{name: "nothing said", block: `{}`, want: `{"functions":{},"tables":{}}`},
		{name: "every key of a field, its numbers exact",
			block: `{"tables":{"items":{"fields":{` +
				`"count":{"type":"integer","min":-1,"max":2.5,"values":[9007199254740993,1]},` +
				`"title":{"type":"text","pattern":"a*/b<&>"},` +
				`"parent_id":{"type":"relation","table":"parents","on_delete":"cascade"}}}}}`,
			want: `{"functions":{},"tables":{"items":{"fields":{` +
				`"count":{"type":"integer","min":-1,"max":2.5,"values":[9007199254740993,1]},` +
				`"title":{"type":"text","pattern":"a*/b<&>"},` +
				`"parent_id":{"type":"relation","table":"parents","on_delete":"cascade"}}}}}`},
		{name: "a former name is not kept", block: `{"tables":{"items":{"fields":{"tags":{"type":"relations","table":"parents","was":"labels"}}}}}`,
			want: `{"functions":{},"tables":{"items":{"fields":{"tags":{"type":"relations","table":"parents"}}}}}`},
		{name: "what is withdrawn stays said",
			block: `{"tables":{"items":{"fields":null,"api":null,"public":null}},"functions":{"f":{"public":false},"g":null}}`,
			want:  `{"functions":{"f":{"public":false},"g":null},"tables":{"items":{"fields":null,"api":false,"public":null}}}`},
		{name: "a filter, its values exact",
			block: `{"tables":{"items":{"api":true,"public":{"fields":["title"],"where":{"count":9007199254740993}}}}}`,
			want:  `{"functions":{},"tables":{"items":{"api":true,"public":{"fields":["title"],"where":{"count":9007199254740993}}}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			encoded, err := setupRules(t, c.block).Encode()
			require.NoError(t, err)
			assert.JSONEq(t, c.want, encoded)

			read, err := DecodeRules([]byte(encoded))
			require.NoError(t, err)
			again, err := read.Encode()
			require.NoError(t, err)
			assert.Equal(t, encoded, again)
			assert.NotContains(t, encoded, "9007199254740992")
		})
	}
}

func Test_Rules_Merged(t *testing.T) {
	under := setupRules(t, `{"tables":{"items":{"api":true,"public":{"fields":["title"]}}},"functions":{"f":{"public":true}}}`)
	cases := []struct {
		name string
		over string
		want string
	}{
		{name: "rules saying nothing change nothing", over: `{}`,
			want: `{"tables":{"items":{"api":true,"public":{"fields":["title"]}}},"functions":{"f":{"public":true}}}`},
		{name: "each key said wins, withdrawn too", over: `{"tables":{"items":{"public":null}},"functions":{"f":{"public":false}}}`,
			want: `{"tables":{"items":{"api":true,"public":null}},"functions":{"f":{"public":false}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			merged, err := under.Merged(setupRules(t, c.over)).Encode()
			require.NoError(t, err)
			assert.JSONEq(t, c.want, merged)
		})
	}
}
