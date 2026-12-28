package rules

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupRulesSchema() *schema.Schema {
	return &schema.Schema{Tables: map[string]*schema.Table{
		"items": {
			Name: "items",
			API:  true,
			Fields: []*schema.Field{
				{Name: "title", Type: schema.Text},
				{Name: "n", Type: schema.Integer},
				{Name: "amount", Type: schema.Decimal},
				{Name: "flag", Type: schema.Boolean},
				{Name: "doc", Type: schema.JSON},
				{Name: "at", Type: schema.Instant},
				{Name: "day", Type: schema.Date},
				{Name: "ref", Type: schema.Relation, Target: "parents"},
				{Name: "tags", Type: schema.Relations, Target: "parents"},
				{Name: "secret", Type: schema.Text},
				{Name: "pic", Type: schema.File},
				{Name: "blob"},
			},
			Public: &schema.Public{
				Fields: []string{"title", "n", "amount", "flag", "doc", "at", "day", "ref", "tags"},
				Where:  map[string]any{},
			},
		},
		"parents": {
			Name:   "parents",
			API:    true,
			Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
		},
	}}
}

func setupView(tb testing.TB, admin bool) *View {
	tb.Helper()
	v, ok := Read(setupRulesSchema(), "items", Who{Administrator: admin})
	require.True(tb, ok)
	return v
}

func setupParams(query string) url.Values {
	params, err := url.ParseQuery(query)
	if err != nil {
		panic(err)
	}
	return params
}

func Test_View_List_Problems(t *testing.T) {
	cases := []struct {
		name  string
		admin bool
		query string
		want  []schema.Problem
	}{
		{name: "a valid request has none", query: "as=visitor&sort=-n,title&limit=2&include=ref&filter[n][gte]=1&filter[title]=a"},
		{name: "an unknown field", query: "filter[nope]=1", want: []schema.Problem{{Path: "filter[nope]", Code: schema.CodeUnknown}}},
		{name: "a hidden field for a visitor", query: "filter[secret]=x", want: []schema.Problem{{Path: "filter[secret]", Code: schema.CodeUnknown}}},
		{name: "a hidden field for the administrator", admin: true, query: "filter[secret]=x"},
		{name: "a column of another kind", admin: true, query: "filter[blob]=x", want: []schema.Problem{{Path: "filter[blob]", Code: schema.CodeUnknown}}},
		{name: "an unknown operator", query: "filter[n][foo]=1", want: []schema.Problem{{Path: "filter[n][foo]", Code: schema.CodeUnknown}}},
		{name: "text takes no has", query: "filter[title][has]=x", want: []schema.Problem{{Path: "filter[title][has]", Code: schema.CodeUnknown}}},
		{name: "text takes contains", query: "filter[title][contains]=x"},
		{name: "integer takes no contains", query: "filter[n][contains]=1", want: []schema.Problem{{Path: "filter[n][contains]", Code: schema.CodeUnknown}}},
		{name: "decimal takes no contains", query: "filter[amount][contains]=1", want: []schema.Problem{{Path: "filter[amount][contains]", Code: schema.CodeUnknown}}},
		{name: "boolean takes no contains", query: "filter[flag][contains]=x", want: []schema.Problem{{Path: "filter[flag][contains]", Code: schema.CodeUnknown}}},
		{name: "date takes no contains", query: "filter[day][contains]=x", want: []schema.Problem{{Path: "filter[day][contains]", Code: schema.CodeUnknown}}},
		{name: "instant takes no contains", query: "filter[at][contains]=x", want: []schema.Problem{{Path: "filter[at][contains]", Code: schema.CodeUnknown}}},
		{name: "json takes no contains", query: "filter[doc][contains]=x", want: []schema.Problem{{Path: "filter[doc][contains]", Code: schema.CodeUnknown}}},
		{name: "relation takes no contains", query: "filter[ref][contains]=x", want: []schema.Problem{{Path: "filter[ref][contains]", Code: schema.CodeUnknown}}},
		{name: "relations take no contains", query: "filter[tags][contains]=x", want: []schema.Problem{{Path: "filter[tags][contains]", Code: schema.CodeUnknown}}},
		{name: "file takes no contains", admin: true, query: "filter[pic][contains]=x", want: []schema.Problem{{Path: "filter[pic][contains]", Code: schema.CodeUnknown}}},
		{name: "integer takes no has", query: "filter[n][has]=1", want: []schema.Problem{{Path: "filter[n][has]", Code: schema.CodeUnknown}}},
		{name: "decimal takes no has", query: "filter[amount][has]=1", want: []schema.Problem{{Path: "filter[amount][has]", Code: schema.CodeUnknown}}},
		{name: "boolean takes no order", query: "filter[flag][lt]=1", want: []schema.Problem{{Path: "filter[flag][lt]", Code: schema.CodeUnknown}}},
		{name: "date takes no has", query: "filter[day][has]=2026-01-01", want: []schema.Problem{{Path: "filter[day][has]", Code: schema.CodeUnknown}}},
		{name: "instant takes no has", query: "filter[at][has]=2026-01-01", want: []schema.Problem{{Path: "filter[at][has]", Code: schema.CodeUnknown}}},
		{name: "json takes no equality", query: "filter[doc][eq]=1", want: []schema.Problem{{Path: "filter[doc][eq]", Code: schema.CodeUnknown}}},
		{name: "json takes no order", query: "filter[doc][gt]=1", want: []schema.Problem{{Path: "filter[doc][gt]", Code: schema.CodeUnknown}}},
		{name: "relation takes no order", query: "filter[ref][lt]=x", want: []schema.Problem{{Path: "filter[ref][lt]", Code: schema.CodeUnknown}}},
		{name: "relation takes no has", query: "filter[ref][has]=x", want: []schema.Problem{{Path: "filter[ref][has]", Code: schema.CodeUnknown}}},
		{name: "relations take has alone", query: "filter[tags][eq]=x", want: []schema.Problem{{Path: "filter[tags][eq]", Code: schema.CodeUnknown}}},
		{name: "relations take no null", query: "filter[tags][null]=true", want: []schema.Problem{{Path: "filter[tags][null]", Code: schema.CodeUnknown}}},
		{name: "a filter of an integer that is not one", query: "filter[n]=abc", want: []schema.Problem{{Path: "filter[n]", Code: schema.CodeType, Params: map[string]any{"type": "integer"}}}},
		{name: "a null that is not a boolean", query: "filter[flag][null]=x", want: []schema.Problem{{Path: "filter[flag][null]", Code: schema.CodeType, Params: map[string]any{"type": "boolean"}}}},
		{name: "an unknown parameter", query: "foo=1", want: []schema.Problem{{Path: "foo", Code: schema.CodeUnknown}}},
		{name: "a limit of zero", query: "limit=0", want: []schema.Problem{{Path: "limit", Code: schema.CodeMin, Params: map[string]any{"min": 1}}}},
		{name: "a limit above 200", query: "limit=201", want: []schema.Problem{{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": 200}}}},
		{name: "a limit beyond int64", query: "limit=99999999999999999999", want: []schema.Problem{{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": 200}}}},
		{name: "a limit that is not a number", query: "limit=abc", want: []schema.Problem{{Path: "limit", Code: schema.CodeType, Params: map[string]any{"type": "integer"}}}},
		{name: "a sort given twice", query: "sort=n&sort=title", want: []schema.Problem{{Path: "sort", Code: schema.CodeDuplicate}}},
		{name: "an include given twice", query: "include=ref&include=tags", want: []schema.Problem{{Path: "include", Code: schema.CodeDuplicate}}},
		{name: "a limit given twice", query: "limit=1&limit=2", want: []schema.Problem{{Path: "limit", Code: schema.CodeDuplicate}}},
		{name: "an as given twice", query: "as=visitor&as=visitor", want: []schema.Problem{{Path: "as", Code: schema.CodeDuplicate}}},
		{name: "an empty sort", query: "sort=", want: []schema.Problem{{Path: "sort", Code: schema.CodeUnknown}}},
		{name: "an empty include", query: "include=", want: []schema.Problem{{Path: "include", Code: schema.CodeUnknown}}},
		{name: "an as that is neither", query: "as=x", want: []schema.Problem{{Path: "as", Code: schema.CodeUnknown}}},
		{name: "501 filter values", query: strings.Repeat("filter[n]=1&", 501), want: []schema.Problem{{Path: "filter[n]", Code: schema.CodeMax, Params: map[string]any{"max": 500}}}},
		{name: "every problem at once, sorted by path", query: "zeta=1&filter[nope]=2&limit=0&as=x&filter[n]=abc",
			want: []schema.Problem{
				{Path: "as", Code: schema.CodeUnknown},
				{Path: "filter[n]", Code: schema.CodeType, Params: map[string]any{"type": "integer"}},
				{Path: "filter[nope]", Code: schema.CodeUnknown},
				{Path: "limit", Code: schema.CodeMin, Params: map[string]any{"min": 1}},
				{Path: "zeta", Code: schema.CodeUnknown},
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems := setupView(t, c.admin).List(setupParams(c.query))
			if c.want == nil {
				assert.Nil(t, problems)
				assert.NotNil(t, q)
				return
			}
			assert.Nil(t, q)
			assert.Equal(t, c.want, problems)
		})
	}
}

func Test_View_One_Problems(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  []schema.Problem
	}{
		{name: "as and include are valid", query: "as=visitor&include=ref"},
		{name: "every parameter but include and as is unknown", query: "sort=n&limit=1&filter[n]=1&cursor=x",
			want: []schema.Problem{
				{Path: "cursor", Code: schema.CodeUnknown},
				{Path: "filter[n]", Code: schema.CodeUnknown},
				{Path: "limit", Code: schema.CodeUnknown},
				{Path: "sort", Code: schema.CodeUnknown},
			}},
		{name: "an include of a field that is not a relation", query: "include=title", want: []schema.Problem{{Path: "include", Code: schema.CodeUnknown}}},
		{name: "an include given twice", query: "include=ref&include=tags", want: []schema.Problem{{Path: "include", Code: schema.CodeDuplicate}}},
		{name: "an as that is neither", query: "as=x", want: []schema.Problem{{Path: "as", Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems := setupView(t, false).One("a", setupParams(c.query))
			if c.want == nil {
				assert.Nil(t, problems)
				assert.NotNil(t, q)
				return
			}
			assert.Nil(t, q)
			assert.Equal(t, c.want, problems)
		})
	}
}
