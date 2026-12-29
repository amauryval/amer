package rules

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupBareView(tb testing.TB) *View {
	tb.Helper()
	s := &schema.Schema{Tables: map[string]*schema.Table{
		"bare": {Name: "bare", API: true, Fields: []*schema.Field{{Name: "n", Type: schema.Integer}}},
	}}
	v, ok := Read(s, "bare", Who{Administrator: true})
	require.True(tb, ok)
	return v
}

func setupCursorOf(q *Query) string {
	values := make([]any, len(q.keys))
	for i := range values {
		values[i] = "x"
	}
	content, err := json.Marshal(map[string]any{"l": q.fingerprint, "v": values})
	if err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(content)
}

func Test_Holds(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		words string
		want  bool
	}{
		{name: "every word", text: "Pond Garden", words: "garden pond", want: true},
		{name: "capitals and accents", text: "ÉTÉ", words: "été", want: true},
		{name: "a word missing", text: "pond", words: "pond garden"},
		{name: "a word in no text", text: "", words: "pond"},
		{name: "no word asked", text: "pond", words: "", want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, Holds(c.text, c.words))
		})
	}
}

func Test_View_List_search(t *testing.T) {
	cases := []struct {
		name  string
		admin bool
		query string
		want  []schema.Problem
	}{
		{name: "ten words", query: "search=a+b+c+d+e+f+g+h+i+j"},
		{name: "a blank search", query: "search="},
		{name: "eleven words", query: "search=a+b+c+d+e+f+g+h+i+j+k",
			want: []schema.Problem{{Path: ParamSearch, Code: schema.CodeMax, Params: map[string]any{"max": 10}}}},
		{name: "a field that is not text", query: "search_in=n",
			want: []schema.Problem{{Path: ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "a field that is not text among texts", query: "search_in=title,n",
			want: []schema.Problem{{Path: ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "the system field id", query: "search_in=id",
			want: []schema.Problem{{Path: ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "a text hidden from a visitor", query: "search_in=secret",
			want: []schema.Problem{{Path: ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "a text an administrator reads", admin: true, query: "search_in=secret"},
		{name: "a search given twice", query: "search=a&search=b",
			want: []schema.Problem{{Path: ParamSearch, Code: "duplicate"}}},
		{name: "search_in given twice", query: "search_in=title&search_in=title",
			want: []schema.Problem{{Path: ParamSearchIn, Code: "duplicate"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, problems := setupView(t, c.admin).List(setupParams(c.query))

			assert.Equal(t, c.want, problems)
		})
	}
}

func Test_View_List_searchNoText(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  []schema.Problem
	}{
		{name: "a search", query: "search=a",
			want: []schema.Problem{{Path: ParamSearch, Code: schema.CodeUnknown}}},
		{name: "a search in", query: "search_in=n",
			want: []schema.Problem{{Path: ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "both", query: "search=a&search_in=n",
			want: []schema.Problem{{Path: ParamSearch, Code: schema.CodeUnknown}, {Path: ParamSearchIn, Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, problems := setupBareView(t).List(setupParams(c.query))

			assert.Equal(t, c.want, problems)
		})
	}
}

func Test_View_List_searchCursor(t *testing.T) {
	first, problems := setupView(t, true).List(setupParams("search=pond+garden&search_in=title"))
	require.Nil(t, problems)
	cursor := setupCursorOf(first)
	cases := []struct {
		name  string
		query string
		want  []schema.Problem
	}{
		{name: "the same words in another order", query: "search=garden+pond&search_in=title&cursor=" + cursor},
		{name: "another word", query: "search=pond&search_in=title&cursor=" + cursor,
			want: []schema.Problem{{Path: ParamCursor, Code: schema.CodeUnknown}}},
		{name: "the search left out", query: "search=pond+garden&cursor=" + cursor,
			want: []schema.Problem{{Path: ParamCursor, Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, problems := setupView(t, true).List(setupParams(c.query))

			assert.Equal(t, c.want, problems)
		})
	}
}
