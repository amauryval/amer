package gen_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_OpenAPI_search(t *testing.T) {
	document := setupDocument(t, setupSample(t), sampleServed)
	parameters := dig(t, document, "paths", "/api/table/notes", "get", "parameters").([]any)
	cases := []struct {
		name string
		want string
	}{
		{name: "search", want: `{"name":"search","in":"query","schema":{"type":"string"}}`},
		{name: "search_in", want: `{"name":"search_in","in":"query",` +
			`"schema":{"type":"array","items":{"type":"string","enum":["title","status","secret"]}},` +
			`"style":"form","explode":false}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got any
			for _, parameter := range parameters {
				if dig(t, parameter, "name") == c.name {
					got = parameter
				}
			}
			require.NotNil(t, got)
			encoded, err := json.Marshal(got)
			require.NoError(t, err)
			assert.JSONEq(t, c.want, string(encoded))
		})
	}
}
