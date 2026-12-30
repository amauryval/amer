package datafile

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Reader_Columns_Separators(t *testing.T) {
	cases := []struct {
		name      string
		delimiter string
	}{
		{name: "semicolon", delimiter: ";"},
		{name: "comma", delimiter: ","},
		{name: "tab", delimiter: "\t"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, "a"+c.delimiter+"b\n1"+c.delimiter+"x\n2"+c.delimiter+"y\n")
			table := setupTable(t, setupReader(t, contents), src, nil)
			require.Len(t, table.Columns, 2)
			assert.Equal(t, "a", table.Columns[0].Name)
			assert.Equal(t, "b", table.Columns[1].Name)
			assert.Equal(t, schema.Integer, table.Columns[0].Found)
			assert.Equal(t, schema.Text, table.Columns[1].Found)
		})
	}
}

func Test_Reader_Columns_EmptyHeader(t *testing.T) {
	contents := setupContents(t)
	src := setupCSV(t, contents, ";b\n1;2\n")
	table := setupTable(t, setupReader(t, contents), src, nil)
	require.Len(t, table.Columns, 2)
	assert.NotEmpty(t, table.Columns[0].Name)
	assert.Equal(t, "b", table.Columns[1].Name)
}

func Test_Reader_Columns_CSVTypes(t *testing.T) {
	cases := []struct {
		name   string
		values []string
		want   schema.Type
	}{
		{name: "text", values: []string{"a", "b"}, want: schema.Text},
		{name: "zero ahead stays text", values: []string{"01234", "02345"}, want: schema.Text},
		{name: "integer", values: []string{"1", "-2"}, want: schema.Integer},
		{name: "decimal", values: []string{"1.5", "2.25"}, want: schema.Decimal},
		{name: "boolean", values: []string{"true", "false"}, want: schema.Boolean},
		{name: "date", values: []string{"2026-01-02"}, want: schema.Date},
		{name: "day written day first", values: []string{"01/02/2026"}, want: schema.Date},
		{name: "instant", values: []string{"2026-01-02T03:04:05.123Z"}, want: schema.Instant},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, "v\n"+strings.Join(c.values, "\n")+"\n")
			table := setupTable(t, setupReader(t, contents), src, nil)
			require.Len(t, table.Columns, 1)
			assert.Equal(t, c.want, table.Columns[0].Found)
		})
	}
}

func Test_Reader_Columns_ParquetTypes(t *testing.T) {
	cases := []struct {
		name string
		expr string
		want schema.Type
	}{
		{name: "tinyint", expr: "CAST(1 AS TINYINT)", want: schema.Integer},
		{name: "smallint", expr: "CAST(1 AS SMALLINT)", want: schema.Integer},
		{name: "integer", expr: "CAST(1 AS INTEGER)", want: schema.Integer},
		{name: "bigint", expr: "CAST(1 AS BIGINT)", want: schema.Integer},
		{name: "utinyint", expr: "CAST(1 AS UTINYINT)", want: schema.Integer},
		{name: "usmallint", expr: "CAST(1 AS USMALLINT)", want: schema.Integer},
		{name: "uinteger", expr: "CAST(1 AS UINTEGER)", want: schema.Integer},
		{name: "ubigint", expr: "CAST(1 AS UBIGINT)", want: schema.Integer},
		{name: "decimal of scale zero", expr: "CAST(12 AS DECIMAL(10,0))", want: schema.Integer},
		{name: "decimal", expr: "CAST(1.5 AS DECIMAL(10,2))", want: schema.Decimal},
		{name: "float", expr: "CAST(1.5 AS FLOAT)", want: schema.Decimal},
		{name: "double", expr: "CAST(1.5 AS DOUBLE)", want: schema.Decimal},
		{name: "boolean", expr: "true", want: schema.Boolean},
		{name: "date", expr: "DATE '2026-02-01'", want: schema.Date},
		{name: "timestamp", expr: "TIMESTAMP '2026-02-01 03:04:05'", want: schema.Instant},
		{name: "timestamp with zone", expr: "TIMESTAMPTZ '2026-02-01 03:04:05+00'", want: schema.Instant},
		{name: "list", expr: "[1, 2]", want: schema.JSON},
		{name: "struct", expr: "{'a': 1}", want: schema.JSON},
		{name: "uuid", expr: "CAST('8f1c2b3e-0000-4000-8000-000000000000' AS UUID)", want: schema.Text},
		{name: "enum", expr: "CAST('x' AS ENUM('x', 'y'))", want: schema.Text},
		{name: "time", expr: "TIME '12:00:00'", want: schema.Text},
		{name: "blob", expr: `'\x01'::BLOB`, want: schema.Text},
		{name: "varchar", expr: "'text'", want: schema.Text},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupParquet(t, contents, "SELECT "+c.expr+" AS v")
			table := setupTable(t, setupReader(t, contents), src, nil)
			require.Len(t, table.Columns, 1)
			assert.Equal(t, c.want, table.Columns[0].Found)
		})
	}
}

func Test_Reader_Columns_Rows(t *testing.T) {
	cases := []struct {
		name    string
		parquet bool
		text    string
		want    int64
	}{
		{name: "csv", text: "n\n1\n2\n3\n", want: 3},
		{name: "parquet", parquet: true, text: "SELECT * FROM range(7)", want: 7},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, c.text)
			if c.parquet {
				src = setupParquet(t, contents, c.text)
			}
			assert.Equal(t, c.want, setupTable(t, setupReader(t, contents), src, nil).Rows)
		})
	}
}

func Test_Reader_Columns_Refused(t *testing.T) {
	cases := []struct {
		name        string
		values      []string
		typ         schema.Type
		wantRefused int64
	}{
		{name: "integer refuses a word", values: []string{"1", "x", "3"}, typ: schema.Integer, wantRefused: 1},
		{name: "empty values are not counted", values: []string{"1", "", " ", "3"}, typ: schema.Integer},
		{name: "integer takes 12,0", values: []string{"12,0", "3"}, typ: schema.Integer},
		{name: "integer refuses 1.5", values: []string{"12,0", "1.5"}, typ: schema.Integer, wantRefused: 1},
		{name: "decimal takes a decimal comma", values: []string{"1,5", "2"}, typ: schema.Decimal},
		{name: "decimal refuses a word", values: []string{"1,5", "x"}, typ: schema.Decimal, wantRefused: 1},
		{name: "boolean refuses a word", values: []string{"true", "maybe"}, typ: schema.Boolean, wantRefused: 1},
		{name: "date refuses a word", values: []string{"01/02/2026", "soon"}, typ: schema.Date, wantRefused: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var text strings.Builder
			text.WriteString("n;k\n")
			for i, value := range c.values {
				fmt.Fprintf(&text, "%s;r%d\n", value, i)
			}
			contents := setupContents(t)
			src := setupCSV(t, contents, text.String())
			table := setupTable(t, setupReader(t, contents), src, map[string]schema.Type{"n": c.typ})
			require.Len(t, table.Columns, 2)
			assert.Equal(t, c.typ, table.Columns[0].Type)
			require.NotNil(t, table.Columns[0].Refused)
			assert.Equal(t, c.wantRefused, *table.Columns[0].Refused)
			assert.Nil(t, table.Columns[1].Refused)
		})
	}
}

func Test_Reader_Columns_Problems(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	csv := setupCSV(t, contents, "n\n1\n")
	parquet := setupParquet(t, contents, "SELECT 1 AS v")
	cases := []struct {
		name  string
		src   Source
		tried map[string]schema.Type
		want  []schema.Problem
	}{
		{name: "unknown column", src: csv, tried: map[string]schema.Type{"zz": schema.Integer},
			want: []schema.Problem{{Path: "types[zz]", Code: schema.CodeUnknown}}},
		{name: "column of a parquet", src: parquet, tried: map[string]schema.Type{"v": schema.Text},
			want: []schema.Problem{{Path: "types[v]", Code: schema.CodeReadOnly}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := r.Columns(t.Context(), c.src, c.tried)
			assert.Equal(t, c.want, problemsOf(t, err))
		})
	}
}

func Test_Reader_CheckCorrections(t *testing.T) {
	cases := []struct {
		name    string
		parquet bool
		names   []string
		want    []schema.Problem
	}{
		{name: "known column", names: []string{"n"}},
		{name: "unknown column", names: []string{"x"},
			want: []schema.Problem{{Path: "columns.x", Code: schema.CodeUnknown}}},
		{name: "column of a parquet", parquet: true, names: []string{"v"},
			want: []schema.Problem{{Path: "columns", Code: schema.CodeReadOnly}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, "n\n1\n")
			if c.parquet {
				src = setupParquet(t, contents, "SELECT 1 AS v")
			}
			err := setupReader(t, contents).CheckCorrections(t.Context(), src, c.names)
			if c.want == nil {
				require.NoError(t, err)
				return
			}
			assert.Equal(t, c.want, problemsOf(t, err))
		})
	}
}

func Test_Reader_Columns_Windows1252(t *testing.T) {
	contents := setupContents(t)
	src := setupFile(t, contents, "data.csv", []byte("caf\xe9;prix\n\x80;1\nl\x92\xe9t\xe9;2\n"))
	r := setupReader(t, contents)
	table := setupTable(t, r, src, nil)
	require.Len(t, table.Columns, 2)
	assert.Equal(t, "café", table.Columns[0].Name)
	assert.Equal(t, schema.Text, table.Columns[0].Found)
	assert.Equal(t, "prix", table.Columns[1].Name)
	assert.Equal(t, schema.Integer, table.Columns[1].Found)
	assert.Equal(t, []any{"€", "l’été"}, servedOf(setupPage(t, r, src, nil), "café"))
}
