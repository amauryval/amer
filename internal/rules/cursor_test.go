package rules

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_decodeCursor(t *testing.T) {
	cases := []struct {
		name    string
		content string
		raw     bool
		want    []any
	}{
		{name: "every kind of value", content: `{"l":"a","v":["x",null,1.5,9007199254740993]}`, want: []any{"x", nil, 1.5, int64(9007199254740993)}},
		{name: "not base64", content: "!", raw: true},
		{name: "not JSON", content: "x"},
		{name: "something after it", content: `{"l":"a","v":[]} 1`},
		{name: "an unknown key", content: `{"l":"a","v":[],"w":1}`},
		{name: "a value no column holds", content: `{"l":"a","v":[true]}`},
		{name: "a number too large", content: `{"l":"a","v":[1e999]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text := c.content
			if !c.raw {
				text = base64.RawURLEncoding.EncodeToString([]byte(c.content))
			}

			got, ok := decodeCursor(text)

			require.Equal(t, c.want != nil, ok)
			if ok {
				assert.Equal(t, c.want, got.Values)
			}
		})
	}
}

func Test_View_fingerprint(t *testing.T) {
	cases := []struct {
		name     string
		admin    bool
		query    string
		wantSame bool
	}{
		{name: "the same list", query: "filter[n]=1&filter[title]=a&sort=n", wantSame: true},
		{name: "another order of the filters", query: "filter[title]=a&sort=n&filter[n]=1", wantSame: true},
		{name: "another limit", query: "filter[n]=1&filter[title]=a&sort=n&limit=3", wantSame: true},
		{name: "another value", query: "filter[n]=2&filter[title]=a&sort=n"},
		{name: "a filter less", query: "filter[n]=1&sort=n"},
		{name: "another sort", query: "filter[n]=1&filter[title]=a&sort=-n"},
		{name: "another caller", admin: true, query: "filter[n]=1&filter[title]=a&sort=n"},
	}
	first, problems := setupView(t, false).List(setupParams("filter[n]=1&filter[title]=a&sort=n"))
	require.Nil(t, problems)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems := setupView(t, c.admin).List(setupParams(c.query))

			require.Nil(t, problems)
			assert.Equal(t, c.wantSame, first.fingerprint == q.fingerprint)
		})
	}
}
