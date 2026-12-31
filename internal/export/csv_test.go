package export

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func Test_WriteCSV(t *testing.T) {
	cases := []struct {
		name    string
		columns []rules.ExportColumn
		records [][]any
		asked   CSVOptions
		want    string
	}{
		{
			name: "mark, header and values",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("n", schema.Integer, 0),
				setupColumn("d", schema.Decimal, 0), setupColumn("b", schema.Boolean, 0)},
			records: [][]any{{"x", int64(3), 1.5, true}},
			want:    "\ufeffa,n,d,b\nx,3,1.5,true\n",
		},
		{
			name:    "a geometry in WKT",
			columns: []rules.ExportColumn{setupColumn("geom", schema.Geometry, 4326)},
			records: [][]any{{pointGeoJSON}},
			want:    "\ufeffgeom\nPOINT (2.5 48.5)\n",
		},
		{
			name:    "a json and a list as JSON",
			columns: []rules.ExportColumn{setupColumn("j", schema.JSON, 0), setupColumn("l", schema.Files, 0)},
			records: [][]any{{`{"k":"v"}`, `["x","y"]`}},
			want:    "\ufeffj,l\n" + `"{""k"":""v""}","[""x"",""y""]"` + "\n",
		},
		{
			name:    "null as an empty cell",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("n", schema.Integer, 0)},
			records: [][]any{{nil, int64(2)}, {"x", nil}},
			want:    "\ufeffa,n\n,2\nx,\n",
		},
		{
			name:    "a formula is escaped",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0)},
			records: [][]any{{"=1+1"}, {"+x"}, {"-x"}, {"@x"}, {"\tx"}, {"\rx"}},
			want:    "\ufeffa\n'=1+1\n'+x\n'-x\n'@x\n'\tx\n\"'\rx\"\n",
		},
		{
			name:    "a formula is kept when raw",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0)},
			records: [][]any{{"=1+1"}, {"+x"}, {"-x"}, {"@x"}, {"\tx"}, {"\rx"}},
			asked:   CSVOptions{Raw: true},
			want:    "\ufeffa\n=1+1\n+x\n-x\n@x\n\"\tx\"\n\"\rx\"\n",
		},
		{
			name:    "a negative number is not escaped",
			columns: []rules.ExportColumn{setupColumn("d", schema.Decimal, 0), setupColumn("n", schema.Integer, 0)},
			records: [][]any{{-1.5, int64(-1)}},
			want:    "\ufeffd,n\n-1.5,-1\n",
		},
		{
			name:    "semicolon separates and writes decimals with a comma",
			columns: []rules.ExportColumn{setupColumn("a", schema.Text, 0), setupColumn("n", schema.Integer, 0), setupColumn("d", schema.Decimal, 0)},
			records: [][]any{{"x", int64(3), 2.5}},
			asked:   CSVOptions{Semicolon: true},
			want:    "\ufeffa;n;d\nx;3;2,5\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sheet := setupSheet(t, CSV, setupQuery(0, c.columns...), "", nil)
			assert.Equal(t, c.want, writeCSV(t, sheet, setupRows(c.records...), c.asked))
		})
	}
}
