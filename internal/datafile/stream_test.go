package datafile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

var integerColumn = []Wanted{{Column: "n", Type: schema.Integer}}

func numbersCSV(n int) string {
	var b strings.Builder
	b.WriteString("n\n")
	for i := range n {
		fmt.Fprintf(&b, "%d\n", i+1)
	}
	return b.String()
}

func numbersParquet(n int) sourceMaker {
	return parquetSource(fmt.Sprintf("SELECT i AS n FROM range(1, %d) AS t(i)", n+1))
}

func countedRows(n int) ([]int64, [][]any) {
	ranks := make([]int64, n)
	rows := make([][]any, n)
	for i := range n {
		ranks[i] = int64(i + 1)
		rows[i] = []any{int64(i + 1)}
	}
	return ranks, rows
}

func streamOf(t *testing.T, r *Reader, src Source, wanted []Wanted) ([]int64, [][]any) {
	t.Helper()
	var ranks []int64
	var rows [][]any
	err := r.Stream(t.Context(), src, wanted, func(rank int64, values []any) error {
		ranks = append(ranks, rank)
		rows = append(rows, append([]any(nil), values...))
		return nil
	})
	require.NoError(t, err)
	return ranks, rows
}

func bigOf(text string) *big.Int {
	n, _ := new(big.Int).SetString(text, 10)
	return n
}

func Test_Reader_Stream_Rows(t *testing.T) {
	cases := []struct {
		name   string
		n      int
		source sourceMaker
	}{
		{name: "csv", n: 5, source: csvSource(numbersCSV(5))},
		{name: "parquet", n: 5, source: numbersParquet(5)},
		{name: "csv of 20000 rows", n: 20_000, source: csvSource(numbersCSV(20_000))},
		{name: "parquet of 20000 rows", n: 20_000, source: numbersParquet(20_000)},
		{name: "csv of 45000 rows", n: 45_000, source: csvSource(numbersCSV(45_000))},
		{name: "parquet of 45000 rows", n: 45_000, source: numbersParquet(45_000)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			ranks, rows := streamOf(t, r, src, integerColumn)
			wantRanks, wantRows := countedRows(c.n)
			assert.Equal(t, wantRanks, ranks)
			assert.Equal(t, wantRows, rows)
		})
	}
}

func Test_Reader_Stream_Columns(t *testing.T) {
	cases := []struct {
		name   string
		wanted []Wanted
		want   [][]any
	}{
		{name: "in the order asked", wanted: []Wanted{{Column: "c", Type: schema.Text}, {Column: "a", Type: schema.Integer}},
			want: [][]any{{"p", int64(1)}, {"q", int64(2)}}},
		{name: "one column", wanted: []Wanted{{Column: "b", Type: schema.Text}},
			want: [][]any{{"x"}, {"y"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupCSV(t, contents, "a;b;c\n1;x;p\n2;y;q\n")
			_, rows := streamOf(t, r, src, c.wanted)
			assert.Equal(t, c.want, rows)
		})
	}
}

func Test_Reader_Stream_Missing(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, "n\n1\n")
	var visits int64
	err := r.Stream(t.Context(), src, []Wanted{{Column: "n", Type: schema.Integer}, {Column: "zz", Type: schema.Text}},
		func(int64, []any) error {
			visits++
			return nil
		})
	assert.Error(t, err)
	assert.Equal(t, int64(0), visits)
}

func Test_Reader_Stream_Integers(t *testing.T) {
	const bigints = "('9007199254740993'), ('-9223372036854775808'), ('9223372036854775807')"
	bounds := []any{int64(9007199254740993), int64(-9223372036854775808), int64(9223372036854775807)}
	cases := []struct {
		name   string
		source sourceMaker
		want   []any
	}{
		{name: "csv keeps every digit", source: csvSource(
			"n\n9007199254740993\n-9223372036854775808\n9223372036854775807\n"), want: bounds},
		{name: "bigint keeps every digit", source: parquetSource(
			"SELECT CAST(v AS BIGINT) AS n FROM (VALUES " + bigints + ") AS t(v)"), want: bounds},
		{name: "decimal of scale zero keeps every digit", source: parquetSource(
			"SELECT CAST(v AS DECIMAL(38,0)) AS n FROM (VALUES " + bigints + ") AS t(v)"), want: bounds},
		{name: "decimal beyond int64 is not rounded", source: parquetSource(
			"SELECT CAST(v AS DECIMAL(38,0)) AS n FROM (VALUES ('9223372036854775808'), ('-9223372036854775809')) AS t(v)"),
			want: []any{bigOf("9223372036854775808"), bigOf("-9223372036854775809")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			_, rows := streamOf(t, r, src, integerColumn)
			var got []any
			for _, row := range rows {
				got = append(got, row[0])
			}
			assert.Equal(t, c.want, got)
		})
	}
}

func Test_Reader_Stream_Text(t *testing.T) {
	cases := []struct {
		name   string
		source sourceMaker
		wanted []Wanted
		want   [][]any
	}{
		{name: "csv as written", source: csvSource("k;n\n007;1.50\n"),
			wanted: []Wanted{{Column: "k", Type: schema.Text}, {Column: "n", Type: schema.Text}},
			want:   [][]any{{"007", "1.50"}}},
		{name: "parquet as text", source: parquetSource("SELECT 42 AS n, 'héllo' AS t"),
			wanted: []Wanted{{Column: "n", Type: schema.Text}, {Column: "t", Type: schema.Text}},
			want:   [][]any{{"42", "héllo"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			_, rows := streamOf(t, r, src, c.wanted)
			assert.Equal(t, c.want, rows)
		})
	}
}

func Test_Reader_Stream_Values(t *testing.T) {
	cases := []struct {
		name        string
		source      sourceMaker
		corrections map[string]schema.Type
		wanted      []Wanted
		want        [][]any
	}{
		{name: "empty is nil", source: csvSource("n;t\n;a\n1;\n"),
			wanted: []Wanted{{Column: "n", Type: schema.Integer}, {Column: "t", Type: schema.Text}},
			want:   [][]any{{nil, "a"}, {int64(1), nil}}},
		{name: "value the corrected type cannot read is nil", source: csvSource("c;k\n1;a\nx;b\n3;c\n"),
			corrections: map[string]schema.Type{"c": schema.Integer},
			wanted:      []Wanted{{Column: "c", Type: schema.Integer}},
			want:        [][]any{{int64(1)}, {nil}, {int64(3)}}},
		{name: "corrected json is a document", source: csvSource("j\n" + quoted(`{"a":1}`) + "\n"),
			corrections: map[string]schema.Type{"j": schema.JSON},
			wanted:      []Wanted{{Column: "j", Type: schema.JSON}},
			want:        [][]any{{json.RawMessage(`{"a":1}`)}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := c.source(t, contents)
			src.Corrections = c.corrections
			_, rows := streamOf(t, r, src, c.wanted)
			assert.Equal(t, c.want, rows)
		})
	}
}

func Test_Reader_Stream_Geometry(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, "SELECT 1 AS id, ST_Point(2.35, 48.85) AS geom")
	_, rows := streamOf(t, r, src, []Wanted{{Column: "id", Type: schema.Integer}, {Column: "geom", Type: schema.Geometry}})
	require.Len(t, rows, 1)
	assert.Equal(t, int64(1), rows[0][0])
	raw, ok := rows[0][1].(json.RawMessage)
	require.True(t, ok)
	assert.JSONEq(t, `{"type":"Point","coordinates":[2.35,48.85]}`, string(raw))
}

func Test_Reader_Stream_VisitError(t *testing.T) {
	cases := []struct {
		name   string
		n      int
		stopAt int64
	}{
		{name: "at the first row", n: 5, stopAt: 1},
		{name: "past the first range", n: 45_000, stopAt: 20_001},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupCSV(t, contents, numbersCSV(c.n))
			stop := errors.New("stop")
			var visits int64
			err := r.Stream(t.Context(), src, integerColumn, func(rank int64, _ []any) error {
				visits++
				if rank == c.stopAt {
					return stop
				}
				return nil
			})
			assert.ErrorIs(t, err, stop)
			assert.Equal(t, c.stopAt, visits)
		})
	}
}

func Test_Reader_Stream_Canceled(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, numbersCSV(5))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := r.Stream(ctx, src, integerColumn, func(rank int64, _ []any) error {
		if rank == 2 {
			cancel()
		}
		return nil
	})
	assert.ErrorIs(t, err, context.Canceled)
	wantRanks, wantRows := countedRows(5)
	ranks, rows := streamOf(t, r, src, integerColumn)
	assert.Equal(t, wantRanks, ranks)
	assert.Equal(t, wantRows, rows)
	page := setupPage(t, r, src, nil)
	assert.Len(t, page.Items, 5)
}

func Test_Reader_Stream_Repeated(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupCSV(t, contents, numbersCSV(5))
	wantRanks, wantRows := countedRows(5)
	for range 2 {
		ranks, rows := streamOf(t, r, src, integerColumn)
		assert.Equal(t, wantRanks, ranks)
		assert.Equal(t, wantRows, rows)
	}
}
