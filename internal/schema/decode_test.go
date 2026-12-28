package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DecodeBlock(t *testing.T) {
	cases := []struct {
		name    string
		block   string
		wantErr string
	}{
		{name: "tables and functions", block: `{"tables":{"items":{"fields":{"title":{"type":"text"}}}},"functions":{"f":{"public":true}}}`},
		{name: "roles and realtime", block: `{"tables":{"items":{"roles":{"editor":"write"},"realtime":true}}}`},
		{name: "an unknown key is refused", block: `{"Tables":{}}`, wantErr: `unknown key "Tables"`},
		{name: "an unknown key of a table is refused", block: `{"tables":{"items":{"Fields":{}}}}`, wantErr: `unknown key "Fields"`},
		{name: "an unknown key of a field is refused", block: `{"tables":{"items":{"fields":{"title":{"type":"text","nope":1}}}}}`, wantErr: `unknown key "nope"`},
		{name: "an unknown key of public is refused", block: `{"tables":{"items":{"public":{"fields":[],"nope":1}}}}`, wantErr: `unknown key "nope"`},
		{name: "an unknown key of a function is refused", block: `{"functions":{"f":{"Public":true}}}`, wantErr: `unknown key "Public"`},
		{name: "a function opened to users or to roles", block: `{"functions":{"f":{"users":true},"g":{"roles":["a"]}}}`},
		{name: "a function withdrawn", block: `{"functions":{"f":null}}`},
		{name: "null for the users of a function is refused", block: `{"functions":{"f":{"users":null}}}`, wantErr: "users: null"},
		{name: "a blank role of a function is refused", block: `{"functions":{"f":{"roles":[""]}}}`, wantErr: "roles.: required"},
		{name: "a role of a function named twice is refused", block: `{"functions":{"f":{"roles":["a","A"]}}}`, wantErr: "roles.a: duplicate"},
		{name: "data after the value is refused", block: `{"tables":{}} {}`, wantErr: "data after the JSON value"},
		{name: "empty content is refused", block: ``, wantErr: "invalid JSON"},
		{name: "an unknown type is refused", block: `{"tables":{"items":{"fields":{"title":{"type":"blob"}}}}}`, wantErr: `unknown type "blob"`},
		{name: "a missing type is refused", block: `{"tables":{"items":{"fields":{"title":{}}}}}`, wantErr: `unknown type ""`},
		{name: "null for a table is refused", block: `{"tables":{"items":null}}`, wantErr: "an object is expected"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := DecodeBlock([]byte(c.block))
			if c.wantErr == "" {
				require.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, c.wantErr)
		})
	}
}
