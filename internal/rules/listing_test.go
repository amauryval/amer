package rules

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupListingFields() []*schema.Field {
	return append(setupRulesSchema().Tables["items"].Fields,
		&schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326})
}

func listingField(name string) *schema.Field {
	for _, field := range setupListingFields() {
		if field.Name == name {
			return field
		}
	}
	return nil
}

func listingCondition(name, operator string, values ...any) Condition {
	return Condition{Field: listingField(name), Operator: operator, Values: values}
}

func repeated(param string, count int) string {
	return strings.TrimSuffix(strings.Repeat(param+"&", count), "&")
}

func Test_ParseListing(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  Listing
	}{
		{name: "no parameter", want: Listing{Limit: DefaultLimit}},
		{name: "an equality", query: "filter[title]=a",
			want: Listing{Conditions: []Condition{listingCondition("title", OpEquals, "a")}, Limit: DefaultLimit}},
		{name: "a comparison", query: "filter[n][lt]=3",
			want: Listing{Conditions: []Condition{listingCondition("n", OpLess, int64(3))}, Limit: DefaultLimit}},
		{name: "a text contained", query: "filter[title][contains]=a",
			want: Listing{Conditions: []Condition{listingCondition("title", OpContains, "a")}, Limit: DefaultLimit}},
		{name: "several values sorted", query: "filter[title][in]=b&filter[title][in]=a",
			want: Listing{Conditions: []Condition{listingCondition("title", OpAmong, "a", "b")}, Limit: DefaultLimit}},
		{name: "a sort ascending and descending", query: "sort=n,-title",
			want: Listing{Sort: []Order{{Field: listingField("n")}, {Field: listingField("title"), Descending: true}},
				Limit: DefaultLimit}},
		{name: "a column sorted twice", query: "sort=n,-n",
			want: Listing{Sort: []Order{{Field: listingField("n")}}, Limit: DefaultLimit}},
		{name: "a limit", query: "limit=7", want: Listing{Limit: 7}},
		{name: "the most without a box", query: "limit=200", want: Listing{Limit: MaxLimit}},
		{name: "a cursor", query: "cursor=abc", want: Listing{Cursor: "abc", Limit: DefaultLimit}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			listing, problems := ParseListing(setupListingFields(), setupParams(c.query))

			assert.Nil(t, problems)
			assert.Equal(t, c.want, listing)
		})
	}
}

func Test_ParseListing_limit(t *testing.T) {
	cases := []struct {
		name     string
		query    string
		want     int
		problems []schema.Problem
	}{
		{name: "by default", want: DefaultLimit},
		{name: "a box allows 2000", query: "filter[g][bbox]=0,0,1,1&limit=2000", want: MaxBoxLimit},
		{name: "a box refuses 2001", query: "filter[g][bbox]=0,0,1,1&limit=2001",
			problems: []schema.Problem{{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": MaxBoxLimit}}}},
		{name: "no box refuses 201", query: "limit=201",
			problems: []schema.Problem{{Path: "limit", Code: schema.CodeMax, Params: map[string]any{"max": MaxLimit}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			listing, problems := ParseListing(setupListingFields(), setupParams(c.query))

			if c.problems != nil {
				assert.Equal(t, c.problems, problems)
				return
			}
			require.Nil(t, problems)
			assert.Equal(t, c.want, listing.Limit)
		})
	}
}

func Test_ParseListing_refused(t *testing.T) {
	cases := []struct {
		name     string
		query    string
		problems []schema.Problem
	}{
		{name: "an unknown parameter", query: "x=1",
			problems: []schema.Problem{{Path: "x", Code: schema.CodeUnknown}}},
		{name: "an empty cursor", query: "cursor=",
			problems: []schema.Problem{{Path: "cursor", Code: schema.CodeUnknown}}},
		{name: "an unknown column to sort by", query: "sort=nope",
			problems: []schema.Problem{{Path: "sort", Code: schema.CodeUnknown}}},
		{name: "an unknown column to filter", query: "filter[nope]=1",
			problems: []schema.Problem{{Path: "filter[nope]", Code: schema.CodeUnknown}}},
		{name: "501 values", query: repeated("filter[title][in]=a", 501),
			problems: []schema.Problem{{Path: "filter[title][in]", Code: schema.CodeMax, Params: map[string]any{"max": maxFilterValues}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			listing, problems := ParseListing(setupListingFields(), setupParams(c.query))

			assert.Empty(t, listing.Conditions)
			assert.Equal(t, c.problems, problems)
		})
	}
}

func Test_ParseListing_values(t *testing.T) {
	listing, problems := ParseListing(setupListingFields(), setupParams(repeated("filter[title][in]=a", maxFilterValues)))

	assert.Nil(t, problems)
	require.Len(t, listing.Conditions, 1)
	assert.Len(t, listing.Conditions[0].Values, maxFilterValues)
}

func Test_ParseListing_order(t *testing.T) {
	first, problems := ParseListing(setupListingFields(), setupParams("filter[title]=a&filter[n]=1"))
	require.Nil(t, problems)
	second, problems := ParseListing(setupListingFields(), setupParams("filter[n]=1&filter[title]=a"))
	require.Nil(t, problems)

	assert.Equal(t, first.Conditions, second.Conditions)
}

func setupTileFields() []*schema.Field {
	return append(setupListingFields(), &schema.Field{Name: "id", Type: schema.Integer},
		&schema.Field{Name: "doc", Type: schema.JSON})
}

func Test_ParseTileListing(t *testing.T) {
	cases := []struct {
		name           string
		query          string
		wantConditions []Condition
		wantProperties []*schema.Field
		wantProblems   []schema.Problem
	}{
		{name: "no parameter"},
		{name: "an equality", query: "filter[title]=a",
			wantConditions: []Condition{listingCondition("title", OpEquals, "a")}},
		{name: "a comparison", query: "filter[n][lt]=3",
			wantConditions: []Condition{listingCondition("n", OpLess, int64(3))}},
		{name: "several values sorted", query: "filter[title][in]=b&filter[title][in]=a",
			wantConditions: []Condition{listingCondition("title", OpAmong, "a", "b")}},
		{name: "the columns asked in order", query: "fields=title,n",
			wantProperties: []*schema.Field{listingField("title"), listingField("n")}},
		{name: "a column asked twice is kept once", query: "fields=n,title,n",
			wantProperties: []*schema.Field{listingField("n"), listingField("title")}},
		{name: "the id of a file is an ordinary column", query: "fields=id",
			wantProperties: []*schema.Field{{Name: "id", Type: schema.Integer}}},
		{name: "an unknown column", query: "fields=nope",
			wantProblems: []schema.Problem{{Path: "fields", Code: schema.CodeUnknown}}},
		{name: "a json column", query: "fields=doc",
			wantProblems: []schema.Problem{{Path: "fields", Code: schema.CodeUnknown}}},
		{name: "a geometry column", query: "fields=g",
			wantProblems: []schema.Problem{{Path: "fields", Code: schema.CodeUnknown}}},
		{name: "a sort", query: "sort=n",
			wantProblems: []schema.Problem{{Path: "sort", Code: schema.CodeUnknown}}},
		{name: "a limit", query: "limit=3",
			wantProblems: []schema.Problem{{Path: "limit", Code: schema.CodeUnknown}}},
		{name: "a cursor", query: "cursor=abc",
			wantProblems: []schema.Problem{{Path: "cursor", Code: schema.CodeUnknown}}},
		{name: "an unknown filter", query: "filter[nope]=1",
			wantProblems: []schema.Problem{{Path: "filter[nope]", Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conditions, properties, problems := ParseTileListing(setupTileFields(), setupParams(c.query))

			assert.Equal(t, c.wantProblems, problems)
			assert.Equal(t, c.wantConditions, conditions)
			assert.Equal(t, c.wantProperties, properties)
		})
	}
}

func Test_PageCursor(t *testing.T) {
	list := []string{"a", "b"}
	first, err := PageCursor(list, 50)
	require.NoError(t, err)
	again, err := PageCursor(list, 50)
	require.NoError(t, err)
	next, err := PageCursor(list, 100)
	require.NoError(t, err)
	other, err := PageCursor([]string{"a", "c"}, 50)
	require.NoError(t, err)

	assert.Equal(t, first, again)
	assert.NotEqual(t, first, next)
	assert.NotEqual(t, first, other)
}

func Test_ReadPageCursor(t *testing.T) {
	list := []string{"a", "b"}
	cases := []struct {
		name       string
		offset     int64
		readList   []string
		text       string
		wantOffset int64
		wantOK     bool
	}{
		{name: "the page written", offset: 50, readList: list, wantOffset: 50, wantOK: true},
		{name: "the first page", offset: 0, readList: list, wantOK: true},
		{name: "another list", offset: 50, readList: []string{"a", "c"}},
		{name: "a longer list", offset: 50, readList: []string{"a", "b", "c"}},
		{name: "a negative offset", offset: -1, readList: list},
		{name: "garbage", text: "!", readList: list},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text := c.text
			if text == "" {
				var err error
				text, err = PageCursor(list, c.offset)
				require.NoError(t, err)
			}

			offset, ok := ReadPageCursor(text, c.readList)

			assert.Equal(t, c.wantOK, ok)
			if ok {
				assert.Equal(t, c.wantOffset, offset)
			}
		})
	}
}
