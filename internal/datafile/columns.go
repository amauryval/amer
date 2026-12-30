package datafile

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Column is one column of a data file.
type Column struct {
	Name  string      `json:"name"`
	Type  schema.Type `json:"type"`  // the one served
	Found schema.Type `json:"found"` // the one read in the file
	// SRID is that of a geometry, null without an EPSG code, absent for another type.
	SRID json.RawMessage `json:"srid,omitempty" swaggertype:"integer"`
	// Refused is the number of values the type tried would lose.
	Refused *int64 `json:"refused,omitempty"`
}

// Table is a data file seen as a table.
type Table struct {
	Columns []Column `json:"columns"`
	Rows    int64    `json:"rows"`
}

// Columns gives the columns of a file and the number of its rows, as if the types tried were kept.
func (r *Reader) Columns(ctx context.Context, src Source, tried map[string]schema.Type) (_ Table, err error) {
	defer r.vanished(src, &err)
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return Table{}, err
	}
	names := slices.Sorted(maps.Keys(tried))
	if problems := p.uncorrectable(names, func(name string) string { return "types[" + name + "]" }); problems != nil {
		return Table{}, &store.InvalidError{Problems: problems}
	}
	table := Table{Rows: p.rows, Columns: make([]Column, len(p.columns))}
	types := p.typesInForce(src, tried)
	for i, one := range p.columns {
		table.Columns[i] = Column{Name: one.name, Type: types[i], Found: one.found, SRID: one.srid}
	}
	return table, r.countRefused(ctx, src, p, tried, table.Columns)
}

// CheckCorrections refuses to correct what is not a column of a CSV.
func (r *Reader) CheckCorrections(ctx context.Context, src Source, names []string) (err error) {
	defer r.vanished(src, &err)
	if src.Type == files.TypeParquet {
		return &store.InvalidError{Problems: []schema.Problem{readOnly(schema.FileColumns)}}
	}
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return err
	}
	if problems := p.uncorrectable(names, func(name string) string { return schema.FileColumns + "." + name }); problems != nil {
		return &store.InvalidError{Problems: problems}
	}
	return nil
}

func readOnly(path string) schema.Problem {
	return schema.Problem{Path: path, Code: schema.CodeReadOnly}
}

func (p *profile) uncorrectable(names []string, path func(string) string) []schema.Problem {
	var problems schema.Problems
	for _, name := range names {
		switch {
		case p.csv == nil:
			problems = append(problems, readOnly(path(name)))
		case p.find(name) == nil:
			problems.Unknown(path(name))
		}
	}
	return problems
}

// typesInForce are those served: a CSV takes the types kept, then those tried.
func (p *profile) typesInForce(src Source, tried map[string]schema.Type) []schema.Type {
	types := make([]schema.Type, len(p.columns))
	for i, one := range p.columns {
		types[i] = one.found
		if p.csv == nil {
			continue
		}
		for _, given := range []map[string]schema.Type{src.Corrections, tried} {
			if typ, corrected := given[one.name]; corrected {
				types[i] = typ
			}
		}
	}
	return types
}

// countRefused counts, of each column tried, the values that are not empty and would be.
func (r *Reader) countRefused(ctx context.Context, src Source, p *profile, tried map[string]schema.Type,
	columns []Column,
) error {
	var asked []int
	var counts []string
	for i, one := range columns {
		if _, try := tried[one.Name]; try {
			asked = append(asked, i)
			counts = append(counts, "count(*) FILTER (WHERE trim("+duck.Identifier(one.Name)+") <> '' AND ("+
				p.csv.cast(one.Name, one.Type)+") IS NULL)")
		}
	}
	if len(asked) == 0 {
		return nil
	}
	path, err := r.readable(ctx, src, p)
	if err != nil {
		return err
	}
	return r.read(ctx, r.plain, func(ctx context.Context, conn *sql.Conn) error {
		return scan(ctx, conn, len(asked), func(row []any) {
			for at, i := range asked {
				refused, _ := row[at].(int64)
				columns[i].Refused = &refused
			}
		}, "SELECT "+strings.Join(counts, ", ")+" FROM "+p.from(path, false, p.texts()))
	})
}
