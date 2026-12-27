package store

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func Test_Store_Preview(t *testing.T) {
	cases := []struct {
		name         string
		table        string
		public       schema.PublicDefinition
		want         string
		wantFields   []string
		wantMissing  bool
		wantProblems []schema.Problem
	}{
		{name: "the rules given, not those in place", table: "items",
			public: schema.PublicDefinition{Fields: []string{"title", "secret"}, Where: map[string]any{"state": "closed"}},
			want:   "c", wantFields: []string{"id", "title", "secret"}},
		{name: "every record without a condition", table: "items", public: schema.PublicDefinition{Fields: []string{"title"}},
			want: "edcba", wantFields: []string{"id", "title"}},
		{name: "a table that is not served", table: "labels", public: schema.PublicDefinition{Fields: []string{"title"}},
			want: "yx", wantFields: []string{"id", "title"}},
		{name: "an unknown table", table: "nope", wantMissing: true},
		{name: "every problem at once", table: "items",
			public: schema.PublicDefinition{Fields: []string{"title", "nope"}, Where: map[string]any{"n": "x", "gone": 1}},
			wantProblems: []schema.Problem{
				{Path: "public.fields.nope", Code: schema.CodeUnknown},
				{Path: "public.where.gone", Code: schema.CodeUnknown},
				{Path: "public.where.n", Code: schema.CodeType, Params: map[string]any{"type": "integer"}},
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupReadStore(t)
			before := setupDescribed(t, s)

			page, err := s.Preview(context.Background(), c.table, &c.public)

			assert.Equal(t, before, setupDescribed(t, s))
			if c.wantMissing {
				assert.ErrorIs(t, err, ErrNotFound)
				return
			}
			if c.wantProblems != nil {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				assert.ElementsMatch(t, c.wantProblems, invalid.Problems)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, setupTitles(page.Items))
			for name := range page.Items[0] {
				assert.Contains(t, c.wantFields, name)
			}
			assert.Len(t, page.Items[0], len(c.wantFields))
		})
	}
}

func Test_Store_Preview_saved(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle, fieldNumber)
	for i := range 60 {
		setupCreatedID(t, s, "items", Record{"title": "x", "n": i % 2})
	}
	public := &schema.PublicDefinition{Fields: []string{"title"}, Where: map[string]any{"n": 1}}

	previewed, err := s.Preview(context.Background(), "items", public)
	require.NoError(t, err)
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "items",
		`{"fields":[`+fieldTitle+`,`+fieldNumber+`],"api":true,"public":{"fields":["title"],"where":{"n":1}}}`))
	saved, err := s.List(context.Background(), "items", rules.Who{}, url.Values{})

	require.NoError(t, err)
	assert.Equal(t, saved, previewed)
	assert.Len(t, saved.Items, 30)
}

func Test_Store_Describe_Component(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupComponent("geo", setupTable("geo_layers", "title TEXT")),
		setupSeries(setupTable("items", "title TEXT"))))

	described := setupDescribed(t, s)

	assert.Equal(t, "geo", described.Tables["geo_layers"].Component)
	assert.Empty(t, described.Tables["items"].Component)
}
