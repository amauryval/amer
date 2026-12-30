package datafile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

// dialect is how a CSV is written, as found over its whole content.
type dialect struct {
	converted                         bool // whether its version in UTF-8 is read
	delimiter, quote, escape, comment string
	header                            bool
	skip                              int64
	date, instant                     string // the formats found, "" for none
}

// from reads the content, each column as the type of DuckDB given.
func (d *dialect) from(path string, kinds []string) string {
	read := make([]string, len(kinds))
	for i, kind := range kinds {
		read[i] = duck.Literal(kind)
	}
	options := []string{
		duck.Literal(path), "auto_detect = true", "compression = 'none'", "hive_partitioning = false",
		"delim = " + duck.Literal(d.delimiter),
		"quote = " + duck.Literal(d.quote), "escape = " + duck.Literal(d.escape),
		"comment = " + duck.Literal(d.comment), fmt.Sprintf("header = %t", d.header),
		fmt.Sprintf("skip = %d", d.skip), "types = [" + strings.Join(read, ", ") + "]",
	}
	if d.date != "" {
		options = append(options, "dateformat = "+duck.Literal(d.date))
	}
	if d.instant != "" {
		options = append(options, "timestampformat = "+duck.Literal(d.instant))
	}
	return "read_csv(" + strings.Join(options, ", ") + ")"
}

// textKind is the type of DuckDB that reads a value as written.
const textKind = "VARCHAR"

// foundTypes are those of a field for those DuckDB finds in a CSV; any other is read as its text.
var foundTypes = map[string]schema.Type{
	"BOOLEAN": schema.Boolean, "BIGINT": schema.Integer, "HUGEINT": schema.Integer, "DOUBLE": schema.Decimal,
	"DATE": schema.Date, "TIMESTAMP": schema.Instant, "TIMESTAMP WITH TIME ZONE": schema.Instant,
}

// profileCSV finds the separator, the header and the types over the whole file, in UTF-8. One that is
// not in it is read in its version of UTF-8, which only such a file pays for.
func (r *Reader) profileCSV(ctx context.Context, src Source, path string) (*profile, error) {
	p, err := r.sniffed(ctx, path)
	var failed *Failure
	if !errors.As(err, &failed) || failed.Code != CodeUnreadable {
		return p, err
	}
	version, converting := r.converted(ctx, src)
	if converting != nil {
		return nil, converting
	}
	if version == path {
		return nil, err
	}
	if p, err = r.sniffed(ctx, version); err != nil {
		return nil, err
	}
	p.csv.converted = true
	return p, nil
}

func (r *Reader) sniffed(ctx context.Context, path string) (*profile, error) {
	var found *profile
	err := r.read(ctx, r.plain, func(ctx context.Context, conn *sql.Conn) (err error) {
		found, err = sniff(ctx, conn, path)
		return err
	})
	return found, err
}

func sniff(ctx context.Context, conn *sql.Conn, path string) (*profile, error) {
	var delimiter, quote, escape, comment, date, instant sql.NullString
	var header bool
	var skip, columns string
	err := conn.QueryRowContext(ctx, "SELECT Delimiter, Quote, Escape, Comment, HasHeader, SkipRows::VARCHAR, "+
		"DateFormat, TimestampFormat, to_json(Columns)::VARCHAR FROM sniff_csv("+duck.Literal(path)+
		", sample_size = -1, compression = 'none')").
		Scan(&delimiter, &quote, &escape, &comment, &header, &skip, &date, &instant, &columns)
	if err != nil {
		return nil, fmt.Errorf("find how a CSV is written: %w", err)
	}
	skipped, err := strconv.ParseInt(skip, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("read the lines skipped: %w", err)
	}
	p := &profile{csv: &dialect{delimiter: written(delimiter), quote: written(quote),
		escape: written(escape), comment: written(comment), header: header, skip: skipped,
		date: written(date), instant: written(instant)}}
	var named []struct{ Name, Type string }
	if err := json.Unmarshal([]byte(columns), &named); err != nil {
		return nil, fmt.Errorf("read the columns of a CSV: %w", err)
	}
	for _, one := range named {
		kind := one.Type
		found, known := foundTypes[kind]
		if !known {
			kind, found = textKind, schema.Text
		}
		_, typed := parquetColumn(duck.Identifier(one.Name), kind)
		p.columns = append(p.columns, column{name: one.Name, kind: kind, found: found, typed: typed})
	}
	p.rows, err = count(ctx, conn, p.from(path, false, p.texts()))
	return p, err
}

// written is a mark as sniff_csv tells it, "" for none.
func written(mark sql.NullString) string {
	switch mark.String {
	case "(empty)", `\0`, "\x00":
		return ""
	default:
		return mark.String
	}
}
