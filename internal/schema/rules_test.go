package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Rules_Apply(t *testing.T) {
	cases := []struct {
		name   string
		blocks []string
		check  func(t *testing.T, table *Table)
	}{
		{
			name: "an absent key keeps what was said",
			blocks: []string{
				`{"tables":{"items":{"fields":{"title":{"type":"text","max":3}},"api":true}}}`,
				`{"tables":{"items":{"public":{"fields":["title"]}}}}`,
			},
			check: func(t *testing.T, table *Table) {
				assert.Equal(t, 3.0, *table.Field("title").Max)
				assert.True(t, table.API)
				assert.Equal(t, []string{"title"}, table.Public.Fields)
			},
		},
		{
			name: "a fields value replaces the whole map",
			blocks: []string{
				`{"tables":{"items":{"fields":{"title":{"type":"text","pattern":"a"}}}}}`,
				`{"tables":{"items":{"fields":{"title":{"type":"text","max":2}}}}}`,
			},
			check: func(t *testing.T, table *Table) {
				assert.Empty(t, table.Field("title").Pattern)
				assert.Equal(t, 2.0, *table.Field("title").Max)
			},
		},
		{
			name: "a fields value without a field forgets it",
			blocks: []string{
				`{"tables":{"items":{"fields":{"title":{"type":"text","pattern":"a"}}}}}`,
				`{"tables":{"items":{"fields":{}}}}`,
			},
			check: func(t *testing.T, table *Table) {
				assert.Empty(t, table.Field("title").Pattern)
			},
		},
		{
			name: "a null fields withdraws the fields",
			blocks: []string{
				`{"tables":{"items":{"fields":{"title":{"type":"text","pattern":"a"}}}}}`,
				`{"tables":{"items":{"fields":null}}}`,
			},
			check: func(t *testing.T, table *Table) {
				assert.Empty(t, table.Field("title").Pattern)
				assert.Nil(t, table.Field("title").Max)
			},
		},
		{
			name:   "a null api withdraws the api",
			blocks: []string{`{"tables":{"items":{"api":true}}}`, `{"tables":{"items":{"api":null}}}`},
			check: func(t *testing.T, table *Table) {
				assert.False(t, table.API)
			},
		},
		{
			name:   "an api value replaces the earlier one",
			blocks: []string{`{"tables":{"items":{"api":true}}}`, `{"tables":{"items":{"api":false}}}`},
			check: func(t *testing.T, table *Table) {
				assert.False(t, table.API)
			},
		},
		{
			name:   "a null public withdraws the public",
			blocks: []string{`{"tables":{"items":{"public":{"fields":["title"]}}}}`, `{"tables":{"items":{"public":null}}}`},
			check: func(t *testing.T, table *Table) {
				assert.Nil(t, table.Public)
			},
		},
		{
			name: "a public value replaces the earlier one",
			blocks: []string{
				`{"tables":{"items":{"public":{"fields":["title"]}}}}`,
				`{"tables":{"items":{"public":{"fields":["id"]}}}}`,
			},
			check: func(t *testing.T, table *Table) {
				assert.Equal(t, []string{"id"}, table.Public.Fields)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupSchema(t, setupItemsColumns(), c.blocks...)
			c.check(t, s.Tables["items"])
		})
	}
}

func Test_Rules_Drop(t *testing.T) {
	cases := []struct {
		name    string
		drop    []string
		wantAPI bool
		wantMax bool
	}{
		{name: "a dropped table forgets all it was said", drop: []string{"items"}},
		{name: "another table keeps what it was said", drop: []string{"parents"}, wantAPI: true, wantMax: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rules := setupRules(t, `{"tables":{"items":{"api":true,"fields":{"title":{"type":"text","max":3}}}}}`)
			rules.Drop(c.drop...)
			s, err := Resolve(rules, setupItemsColumns())
			require.NoError(t, err)
			assert.Equal(t, c.wantAPI, s.Tables["items"].API)
			assert.Equal(t, c.wantMax, s.Tables["items"].Field("title").Max != nil)
		})
	}
}

func Test_Rules_Functions(t *testing.T) {
	cases := []struct {
		name   string
		blocks []string
		want   FunctionAccess
	}{
		{name: "public true opens the function", blocks: []string{`{"functions":{"f":{"public":true}}}`}, want: FunctionAccess{Public: true}},
		{name: "public false closes it", blocks: []string{`{"functions":{"f":{"public":true}}}`, `{"functions":{"f":{"public":false}}}`}},
		{name: "a null function closes it", blocks: []string{`{"functions":{"f":{"public":true}}}`, `{"functions":{"f":null}}`}},
		{name: "users open the function to the users", blocks: []string{`{"functions":{"f":{"users":true}}}`}, want: FunctionAccess{Users: true}},
		{name: "roles open the function to them, sorted", blocks: []string{`{"functions":{"f":{"roles":["b","a"]}}}`}, want: FunctionAccess{Roles: []string{"a", "b"}}},
		{name: "a closing over users closes it", blocks: []string{`{"functions":{"f":{"users":true}}}`, `{"functions":{"f":{"public":false}}}`}},
		{name: "a closing over roles closes it", blocks: []string{`{"functions":{"f":{"roles":["a"]}}}`, `{"functions":{"f":{"public":false}}}`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupSchema(t, setupItemsColumns(), c.blocks...)
			assert.Equal(t, c.want, s.Functions["f"])
		})
	}
}
