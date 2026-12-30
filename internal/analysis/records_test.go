package analysis

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const kindQuery = "SELECT typeof(n), n FROM items ORDER BY n"

func Test_Analyzer_Analyze_Records(t *testing.T) {
	cases := []struct {
		name       string
		source     string
		sourceArgs []any
		query      string
		args       []any
		want       [][]any
	}{
		{
			name:   "integers are BIGINT",
			source: "SELECT 1 AS n UNION ALL SELECT 2",
			query:  kindQuery,
			want:   [][]any{{"BIGINT", int64(1)}, {"BIGINT", int64(2)}},
		},
		{
			name:   "the largest integer is exact",
			source: "SELECT 9223372036854775807 AS n",
			query:  kindQuery,
			want:   [][]any{{"BIGINT", int64(9223372036854775807)}},
		},
		{
			name:   "an integer beyond 2^53 alone is BIGINT",
			source: "SELECT 9007199254740993 AS n",
			query:  kindQuery,
			want:   [][]any{{"BIGINT", int64(9007199254740993)}},
		},
		{
			name:   "reals are DOUBLE",
			source: "SELECT 0.5 AS n UNION ALL SELECT 2.25",
			query:  kindQuery,
			want:   [][]any{{"DOUBLE", 0.5}, {"DOUBLE", 2.25}},
		},
		{
			name:   "integers and reals within 2^53 are DOUBLE",
			source: "SELECT 1 AS n UNION ALL SELECT 0.5",
			query:  kindQuery,
			want:   [][]any{{"DOUBLE", 0.5}, {"DOUBLE", 1.0}},
		},
		{
			name:   "integers and reals with an integer beyond 2^53 are text",
			source: "SELECT 9007199254740993 AS n UNION ALL SELECT 0.5",
			query:  kindQuery,
			want:   [][]any{{"VARCHAR", "0.5"}, {"VARCHAR", "9007199254740993"}},
		},
		{
			name:   "texts are VARCHAR",
			source: "SELECT 'a' AS n UNION ALL SELECT 'b'",
			query:  kindQuery,
			want:   [][]any{{"VARCHAR", "a"}, {"VARCHAR", "b"}},
		},
		{
			name:   "a mix of integers and texts is text",
			source: "SELECT 1 AS n UNION ALL SELECT 'a'",
			query:  kindQuery,
			want:   [][]any{{"VARCHAR", "1"}, {"VARCHAR", "a"}},
		},
		{
			name:   "an empty source gives a NULL sum and a count of 0",
			source: "SELECT 1 AS n WHERE 0",
			query:  "SELECT sum(n), count(*) FROM items",
			want:   [][]any{{nil, int64(0)}},
		},
		{
			name:       "arguments of the source apply",
			source:     "SELECT n FROM (SELECT 1 AS n UNION ALL SELECT 2 UNION ALL SELECT 3) WHERE n > ?",
			sourceArgs: []any{1},
			query:      "SELECT n FROM items ORDER BY n",
			want:       [][]any{{int64(2)}, {int64(3)}},
		},
		{
			name:   "arguments of the question apply",
			source: "SELECT 1 AS n UNION ALL SELECT 2 UNION ALL SELECT 3",
			query:  "SELECT n FROM items WHERE n > ? ORDER BY n",
			args:   []any{1},
			want:   [][]any{{int64(2)}, {int64(3)}},
		},
		{
			name:       "arguments of the source and of the question both apply",
			source:     "SELECT n FROM (SELECT 1 AS n UNION ALL SELECT 2 UNION ALL SELECT 3) WHERE n > ?",
			sourceArgs: []any{1},
			query:      "SELECT n FROM items WHERE n < ? ORDER BY n",
			args:       []any{3},
			want:       [][]any{{int64(2)}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			asked := Analysis{Sources: map[string]Source{"items": Records(c.source, c.sourceArgs...)}, Query: c.query, Args: c.args}
			assert.Equal(t, c.want, setupAnswer(t, r.analyzer, asked))
		})
	}
}
