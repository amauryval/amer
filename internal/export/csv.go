package export

import (
	"bufio"
	"context"
	"encoding/csv"
	"io"
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const (
	// mark tells Excel the file is in UTF-8.
	mark = "\ufeff"
	// formulaStarts are the characters a spreadsheet takes a cell beginning with for a formula.
	formulaStarts = "=+-@\t\r"
	written       = 32 << 10
)

type csvFile struct {
	out    *bufio.Writer
	writer *csv.Writer
	asked  CSVOptions
	cells  []string
}

// WriteCSV writes the sheet as CSV.
func (s *Sheet) WriteCSV(ctx context.Context, w io.Writer, rows Rows, asked CSVOptions) error {
	out := bufio.NewWriterSize(w, written)
	file := &csvFile{out: out, writer: csv.NewWriter(out), asked: asked, cells: make([]string, len(s.columns))}
	if asked.Semicolon {
		file.writer.Comma = ';'
	}
	if _, err := out.WriteString(mark); err != nil {
		return err
	}
	for i, column := range s.columns {
		file.cells[i] = file.text(column.Name)
	}
	if err := file.line(); err != nil {
		return err
	}
	err := s.each(ctx, rows, func(values []any) error { return file.record(s.columns, values) })
	if err != nil {
		return err
	}
	return out.Flush()
}

func (f *csvFile) record(columns []rules.ExportColumn, values []any) error {
	for i, value := range values {
		switch v := value.(type) {
		case nil:
			f.cells[i] = ""
		case string:
			if columns[i].Field.Type == schema.Geometry {
				v, _ = schema.WKT(v).(string)
			}
			f.cells[i] = f.text(v)
		default:
			content, err := encoded(v)
			if err != nil {
				return err
			}
			f.cells[i] = string(content)
			if f.asked.Semicolon && columns[i].Field.Type == schema.Decimal {
				f.cells[i] = strings.Replace(f.cells[i], ".", ",", 1)
			}
		}
	}
	return f.line()
}

func (f *csvFile) text(value string) string {
	if !f.asked.Raw && value != "" && strings.IndexByte(formulaStarts, value[0]) >= 0 {
		return "'" + value
	}
	return value
}

// line writes the cells in out, which the writer of CSV writes in too, its buffer being large enough
// to be taken as it is: nothing is flushed line by line.
func (f *csvFile) line() error {
	// A line with one empty cell would be a blank one, which a reader skips.
	if len(f.cells) == 1 && f.cells[0] == "" {
		_, err := f.out.WriteString("\"\"\n")
		return err
	}
	return f.writer.Write(f.cells)
}
