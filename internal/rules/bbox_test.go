package rules

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_View_List_bbox(t *testing.T) {
	typed := []schema.Problem{{Path: "filter[g][bbox]", Code: schema.CodeType, Params: map[string]any{"type": "bbox"}}}
	unknown := func(path string) []schema.Problem { return []schema.Problem{{Path: path, Code: schema.CodeUnknown}} }
	cases := []struct {
		name  string
		admin bool
		query string
		want  []schema.Problem
	}{
		{name: "four numbers", query: "filter[g][bbox]=0,0,1,1"},
		{name: "a negative and a decimal number", query: "filter[g][bbox]=-1.5,0,2.25,3"},
		{name: "a minimum equal to its maximum", query: "filter[g][bbox]=1,1,1,1"},
		{name: "three numbers", query: "filter[g][bbox]=0,0,1", want: typed},
		{name: "five numbers", query: "filter[g][bbox]=0,0,1,1,1", want: typed},
		{name: "a NaN", query: "filter[g][bbox]=NaN,0,1,1", want: typed},
		{name: "an infinity", query: "filter[g][bbox]=Inf,0,1,1", want: typed},
		{name: "a negative infinity", query: "filter[g][bbox]=0,0,-Inf,1", want: typed},
		{name: "a text", query: "filter[g][bbox]=a,b,c,d", want: typed},
		{name: "empty", query: "filter[g][bbox]=", want: typed},
		{name: "a minimum x above its maximum", query: "filter[g][bbox]=2,0,1,1", want: typed},
		{name: "a minimum y above its maximum", query: "filter[g][bbox]=0,2,1,1", want: typed},
		{name: "a text field", query: "filter[title][bbox]=0,0,1,1", want: unknown("filter[title][bbox]")},
		{name: "an absent field", query: "filter[nope][bbox]=0,0,1,1", want: unknown("filter[nope][bbox]")},
		{name: "a hidden field for a visitor", query: "filter[secret][bbox]=0,0,1,1", want: unknown("filter[secret][bbox]")},
		{name: "a hidden field for the administrator", admin: true, query: "filter[secret][bbox]=0,0,1,1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems := setupGeometryView(t, c.admin).List(setupParams(c.query))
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

func Test_View_List_bboxTwice(t *testing.T) {
	q, problems := setupGeometryView(t, false).List(setupParams("filter[g][bbox]=0,0,1,1&filter[g][bbox]=2,3,4,5"))
	assert.Nil(t, q)
	assert.Equal(t, []schema.Problem{{Path: "filter[g][bbox]", Code: schema.CodeDuplicate}}, problems)
}

func Test_View_List_bboxEachField(t *testing.T) {
	q, problems := setupGeometryView(t, true).List(setupParams("filter[g][bbox]=0,0,1,1&filter[secret][bbox]=2,3,4,5"))
	require.Nil(t, problems)
	require.NotNil(t, q)
	assert.Equal(t, 2, strings.Count(q.SQL, "xmax >= ?"))
	assert.Contains(t, q.SQL, schema.BoxTable("items", "g"))
	assert.Contains(t, q.SQL, schema.BoxTable("items", "secret"))
	assert.ElementsMatch(t, []any{0.0, 1.0, 0.0, 1.0, 2.0, 4.0, 3.0, 5.0, 51}, q.Args)
}

func Test_View_List_limit(t *testing.T) {
	cases := []struct {
		name     string
		query    string
		want     int
		problems []schema.Problem
	}{
		{name: "by default", want: 50},
		{name: "a box keeps the default", query: "filter[g][bbox]=0,0,1,1", want: 50},
		{name: "a box allows 2000", query: "filter[g][bbox]=0,0,1,1&limit=2000", want: 2000},
		{name: "a box refuses 2001", query: "filter[g][bbox]=0,0,1,1&limit=2001",
			problems: []schema.Problem{{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": 2000}}}},
		{name: "no box refuses 201", query: "limit=201",
			problems: []schema.Problem{{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": 200}}}},
		{name: "a box on a text field keeps 200", query: "filter[title][bbox]=0,0,1,1&limit=201",
			problems: []schema.Problem{
				{Path: "filter[title][bbox]", Code: schema.CodeUnknown},
				{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": 200}},
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems := setupGeometryView(t, false).List(setupParams(c.query))
			if c.problems != nil {
				assert.Nil(t, q)
				assert.Equal(t, c.problems, problems)
				return
			}
			require.Nil(t, problems)
			require.NotNil(t, q)
			assert.Equal(t, c.want, q.limit)
		})
	}
}
