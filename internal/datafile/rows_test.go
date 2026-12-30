package datafile

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type sourceMaker func(*testing.T, *files.Dir) Source

func csvSource(text string) sourceMaker {
	return func(t *testing.T, contents *files.Dir) Source {
		return setupCSV(t, contents, text)
	}
}

func parquetSource(query string) sourceMaker {
	return func(t *testing.T, contents *files.Dir) Source {
		return setupParquet(t, contents, query)
	}
}

func quoted(text string) string {
	return `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
}

func Test_Reader_Rows_Pages(t *testing.T) {
	cases := []struct {
		name   string
		source sourceMaker
	}{
		{name: "csv", source: csvSource("n\n1\n2\n3\n4\n5\n")},
		{name: "parquet", source: parquetSource("SELECT * FROM range(1, 6) AS t(n)")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			first := setupPage(t, r, src, url.Values{"limit": {"2"}})
			require.NotNil(t, first.Next)
			assert.Equal(t, []any{int64(1), int64(2)}, servedOf(first, "n"))
			second := setupPage(t, r, src, url.Values{"limit": {"2"}, "cursor": {*first.Next}})
			require.NotNil(t, second.Next)
			assert.Equal(t, []any{int64(3), int64(4)}, servedOf(second, "n"))
			last := setupPage(t, r, src, url.Values{"limit": {"2"}, "cursor": {*second.Next}})
			assert.Equal(t, []any{int64(5)}, servedOf(last, "n"))
			assert.Nil(t, last.Next)
		})
	}
}

func Test_Reader_Rows_Sort(t *testing.T) {
	sources := []struct {
		name   string
		source sourceMaker
	}{
		{name: "csv", source: csvSource("k;v\nb;1\n;3\na;2\na;4\nb;5\n")},
		{name: "parquet", source: parquetSource(
			"SELECT * FROM (VALUES ('b', 1), (NULL, 3), ('a', 2), ('a', 4), ('b', 5)) AS t(k, v)")},
	}
	sorts := []struct {
		name string
		sort string
		want []any
	}{
		{name: "ascending, empty lowest, ties in file order", sort: "k",
			want: []any{int64(3), int64(2), int64(4), int64(1), int64(5)}},
		{name: "descending, empty lowest, ties in file order", sort: "-k",
			want: []any{int64(1), int64(5), int64(2), int64(4), int64(3)}},
	}
	for _, s := range sources {
		t.Run(s.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := s.source(t, contents)
			for _, c := range sorts {
				t.Run(c.name, func(t *testing.T) {
					page := setupPage(t, r, src, url.Values{"sort": {c.sort}})
					assert.Equal(t, c.want, servedOf(page, "v"))
				})
			}
		})
	}
}

func Test_Reader_Rows_Filters(t *testing.T) {
	cases := []struct {
		name   string
		params url.Values
		column string
		want   []any
	}{
		{name: "eq", params: url.Values{"filter[n]": {"2"}}, column: "n", want: []any{int64(2)}},
		{name: "ne keeps the empty", params: url.Values{"filter[n][ne]": {"2"}}, column: "n",
			want: []any{int64(1), int64(3), nil}},
		{name: "lt", params: url.Values{"filter[n][lt]": {"2"}}, column: "n", want: []any{int64(1)}},
		{name: "lte", params: url.Values{"filter[n][lte]": {"2"}}, column: "n", want: []any{int64(1), int64(2)}},
		{name: "gt", params: url.Values{"filter[n][gt]": {"2"}}, column: "n", want: []any{int64(3)}},
		{name: "gte", params: url.Values{"filter[n][gte]": {"2"}}, column: "n", want: []any{int64(2), int64(3)}},
		{name: "in", params: url.Values{"filter[n][in]": {"1", "3"}}, column: "n", want: []any{int64(1), int64(3)}},
		{name: "null", params: url.Values{"filter[n][null]": {"true"}}, column: "n", want: []any{nil}},
		{name: "not null", params: url.Values{"filter[n][null]": {"false"}}, column: "n",
			want: []any{int64(1), int64(2), int64(3)}},
		{name: "contains with capitals and accents", params: url.Values{"filter[t][contains]": {"HÉ"}}, column: "t",
			want: []any{"héllo", "HÉLLO"}},
		{name: "contains folded", params: url.Values{"filter[t][contains]": {"hé"}}, column: "t",
			want: []any{"héllo", "HÉLLO"}},
		{name: "contains without accent", params: url.Values{"filter[t][contains]": {"he"}}, column: "t",
			want: []any{"hello"}},
		{name: "several together", column: "n", want: []any{int64(2)},
			params: url.Values{"filter[n][gte]": {"2"}, "filter[t][contains]": {"HÉ"}}},
	}
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, "n;t\n1;héllo\n2;HÉLLO\n3;hello\n;\n")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page := setupPage(t, r, src, c.params)
			assert.Equal(t, c.want, servedOf(page, c.column))
		})
	}
}

func Test_Reader_Rows_Corrected(t *testing.T) {
	cases := []struct {
		name   string
		params url.Values
		want   []any
	}{
		{name: "filter as the type corrected", params: url.Values{"filter[c][gt]": {"1"}},
			want: []any{int64(3)}},
		{name: "descending, what does not fit is empty", params: url.Values{"sort": {"-c"}},
			want: []any{int64(3), int64(1), int64(1), nil, nil}},
		{name: "ascending, what does not fit is empty", params: url.Values{"sort": {"c"}},
			want: []any{nil, nil, int64(1), int64(1), int64(3)}},
	}
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, "c;k\n1;a\nx;b\n3;c\n;d\n1;e\n")
	src.Corrections = map[string]schema.Type{"c": schema.Integer}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page := setupPage(t, r, src, c.params)
			assert.Equal(t, c.want, servedOf(page, "c"))
		})
	}
}

func Test_Reader_Rows_CursorRefused(t *testing.T) {
	cases := []struct {
		name        string
		params      url.Values
		corrections map[string]schema.Type
		digest      string
		refused     bool
	}{
		{name: "same request"},
		{name: "another filter", params: url.Values{"filter[n][ne]": {"9"}}, refused: true},
		{name: "another sort", params: url.Values{"sort": {"-n"}}, refused: true},
		{name: "other corrections", corrections: map[string]schema.Type{"n": schema.Text}, refused: true},
		{name: "other digest", digest: "other", refused: true},
	}
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, "n\n1\n2\n3\n")
	first := setupPage(t, r, src, url.Values{"limit": {"1"}})
	require.NotNil(t, first.Next)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			asked := src
			asked.Corrections = c.corrections
			if c.digest != "" {
				asked.Digest = c.digest
			}
			params := url.Values{"limit": {"1"}, "cursor": {*first.Next}}
			for name, values := range c.params {
				params[name] = values
			}
			page, err := r.Rows(t.Context(), asked, params)
			if !c.refused {
				require.NoError(t, err)
				assert.Len(t, page.Items, 1)
				return
			}
			assert.Equal(t, []schema.Problem{{Path: "cursor", Code: schema.CodeUnknown}}, problemsOf(t, err))
		})
	}
}

func Test_Reader_Rows_Names(t *testing.T) {
	names := []string{`p;q`, `x y`, `a"b`, `"; DROP`, `file_row_number`, `Name`, `name`}
	var header, values, selected []string
	for i, name := range names {
		header = append(header, quoted(name))
		values = append(values, fmt.Sprintf("v%d", i))
		selected = append(selected, fmt.Sprintf("'v%d' AS %s", i, quoted(name)))
	}
	cases := []struct {
		name   string
		source sourceMaker
	}{
		{name: "csv", source: csvSource(strings.Join(header, ",") + "\n" + strings.Join(values, ",") + "\n")},
		{name: "parquet", source: parquetSource("SELECT " + strings.Join(selected, ", "))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			table := setupTable(t, r, src, nil)
			require.Len(t, table.Columns, len(names))
			page := setupPage(t, r, src, nil)
			require.Len(t, page.Items, 1)
			for i, column := range table.Columns {
				assert.Equal(t, fmt.Sprintf("v%d", i), page.Items[0][column.Name], column.Name)
				filtered := setupPage(t, r, src, url.Values{"filter[" + column.Name + "]": {fmt.Sprintf("v%d", i)}})
				assert.Len(t, filtered.Items, 1, column.Name)
				sorted := setupPage(t, r, src, url.Values{"sort": {column.Name}})
				assert.Len(t, sorted.Items, 1, column.Name)
			}
		})
	}
}

func Test_Reader_Rows_Records(t *testing.T) {
	cases := []struct {
		name string
		expr string
		want any
	}{
		{name: "integer", expr: "CAST(42 AS BIGINT)", want: int64(42)},
		{name: "date", expr: "DATE '2026-02-01'", want: "2026-02-01"},
		{name: "instant with milliseconds", expr: "TIMESTAMP '2026-02-01 03:04:05.123'", want: "2026-02-01T03:04:05.123Z"},
		{name: "not a number", expr: "CAST('NaN' AS DOUBLE)", want: nil},
		{name: "infinity", expr: "CAST('inf' AS DOUBLE)", want: nil},
		{name: "integer beyond 2^53 as the nearest number", expr: "CAST(9007199254740993 AS BIGINT)",
			want: float64(9007199254740993)},
		{name: "list", expr: "[1, 2]", want: json.RawMessage("[1,2]")},
		{name: "structure", expr: "{'a': 1}", want: json.RawMessage(`{"a":1}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupParquet(t, contents, "SELECT "+c.expr+" AS v")
			page := setupPage(t, r, src, nil)
			require.Len(t, page.Items, 1)
			assert.Equal(t, c.want, page.Items[0]["v"])
		})
	}
}

func Test_Reader_Rows_IntegerExact(t *testing.T) {
	cases := []struct {
		name string
		typ  string
	}{
		{name: "bigint", typ: "BIGINT"},
		{name: "decimal of scale zero", typ: "DECIMAL(38,0)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupParquet(t, contents, fmt.Sprintf(
				"SELECT CAST(9007199254740993 AS %[1]s) AS v UNION ALL SELECT CAST(9007199254740992 AS %[1]s)", c.typ))
			page := setupPage(t, r, src, url.Values{"filter[v]": {"9007199254740993"}})
			assert.Equal(t, []any{float64(9007199254740992)}, servedOf(page, "v"))
		})
	}
}

func Test_Reader_Rows_Refused(t *testing.T) {
	cases := []struct {
		name   string
		params url.Values
		path   string
		code   string
	}{
		{name: "unknown parameter", params: url.Values{"foo": {"x"}}, path: "foo", code: schema.CodeUnknown},
		{name: "unknown column to sort", params: url.Values{"sort": {"zz"}}, path: "sort", code: schema.CodeUnknown},
		{name: "unknown column to filter", params: url.Values{"filter[zz]": {"1"}}, path: "filter[zz]",
			code: schema.CodeUnknown},
		{name: "limit not a number", params: url.Values{"limit": {"abc"}}, path: "limit", code: schema.CodeType},
		{name: "limit under one", params: url.Values{"limit": {"0"}}, path: "limit", code: schema.CodeMin},
		{name: "limit above the maximum", params: url.Values{"limit": {"201"}}, path: "limit", code: schema.CodeMax},
		{name: "value not of the type", params: url.Values{"filter[n]": {"abc"}}, path: "filter[n]",
			code: schema.CodeType},
		{name: "empty cursor", params: url.Values{"cursor": {""}}, path: "cursor", code: schema.CodeUnknown},
		{name: "cursor of no list", params: url.Values{"cursor": {"nope"}}, path: "cursor", code: schema.CodeUnknown},
	}
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, "n\n1\n")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := r.Rows(t.Context(), src, c.params)
			problems := problemsOf(t, err)
			require.Len(t, problems, 1)
			assert.Equal(t, c.path, problems[0].Path)
			assert.Equal(t, c.code, problems[0].Code)
		})
	}
}

func Test_Reader_Row(t *testing.T) {
	cases := []struct {
		name   string
		source sourceMaker
	}{
		{name: "csv", source: csvSource("n\n1\n2\n3\n")},
		{name: "parquet", source: parquetSource("SELECT * FROM range(1, 4) AS t(n)")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			page := setupPage(t, r, src, nil)
			require.Len(t, page.Items, 3)
			for i, item := range page.Items {
				row, err := r.Row(t.Context(), src, int64(i+1))
				require.NoError(t, err)
				assert.Equal(t, item, row)
			}
		})
	}
}

func Test_Reader_Row_Refused(t *testing.T) {
	cases := []struct {
		name string
		rank int64
	}{
		{name: "zero", rank: 0},
		{name: "negative", rank: -1},
		{name: "past the end", rank: 4},
	}
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, "n\n1\n2\n3\n")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := r.Row(t.Context(), src, c.rank)
			assert.ErrorIs(t, err, store.ErrNotFound)
		})
	}
}

func Test_Reader_Row_Object(t *testing.T) {
	cases := []struct {
		name   string
		query  string
		params url.Values
	}{
		{name: "the rows of the objects", query: scatter},
		{name: "the rows of the objects filtered", query: scatter, params: url.Values{"filter[id][gte]": {"2"}}},
		{name: "own file_row_number column", query: "SELECT *, id * 10 AS FILE_ROW_NUMBER FROM (" + scatter + ")"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupGeoParquet(t, contents, c.query)
			page := setupPage(t, r, src, nil)
			objects := setupObjects(t, setupTiled(t, r, src, "geom", c.params), schema.Window{})
			require.NotEmpty(t, objects)
			for _, object := range objects {
				rank := object[0].(int64)
				row, err := r.Row(t.Context(), src, rank)
				require.NoError(t, err)
				assert.Equal(t, page.Items[rank-1], row)
			}
		})
	}
}
