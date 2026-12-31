package datafile

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
)

// profilesKept bounds what is remembered of the contents read, which never change.
const profilesKept = 256

type column struct {
	name string
	// kind is the type of DuckDB it is read as.
	kind  string
	found schema.Type
	// typed reads its value as one of the type found.
	typed string
	srid  json.RawMessage // of a geometry, null without an EPSG code; absent for another type
	// box are the columns of the file holding the edges of a geometry, nil without them.
	box *box
}

// profile is what a content is, found once.
type profile struct {
	columns []column
	rows    int64
	csv     *dialect // nil for a Parquet
	spatial bool     // whether reading it takes the spatial extension
}

func (p *profile) find(name string) *column {
	for i := range p.columns {
		if p.columns[i].name == name {
			return &p.columns[i]
		}
	}
	return nil
}

// from is what a question reads the content at path from; kinds are the types a CSV is read as.
func (p *profile) from(path string, numbered bool, kinds []string) string {
	if p.csv != nil {
		return p.csv.from(path, kinds)
	}
	return parquet(path, numbered)
}

// texts reads every column of a CSV as written.
func (p *profile) texts() []string {
	kinds := make([]string, len(p.columns))
	for i := range kinds {
		kinds[i] = textKind
	}
	return kinds
}

// read gives the types of DuckDB the columns are read as to be served with the types, and how each is
// read as one: a CSV column corrected is read as written, then cast.
func (p *profile) read(types []schema.Type) (kinds, values []string) {
	kinds, values = make([]string, len(p.columns)), make([]string, len(p.columns))
	for i, one := range p.columns {
		kinds[i], values[i] = one.kind, one.typed
		if types[i] != one.found {
			kinds[i], values[i] = textKind, p.csv.cast(one.name, types[i])
		}
	}
	return kinds, values
}

func (r *Reader) engineOf(p *profile) *duck.Engine {
	if p.spatial {
		return r.spatial
	}
	return r.plain
}

// profileOf finds what the content of a source is, or why it cannot be read as a table.
func (r *Reader) profileOf(ctx context.Context, src Source) (*profile, error) {
	if src.Type != files.TypeCSV && src.Type != files.TypeParquet {
		return nil, Unreadable(ReasonFormat, nil)
	}
	path, err := r.locate(src)
	if err != nil {
		return nil, err
	}
	key := src.Type + " " + src.Content
	r.mu.Lock()
	known := r.profiles[key]
	r.mu.Unlock()
	if known != nil {
		return known, nil
	}
	var p *profile
	if src.Type == files.TypeParquet {
		p, err = r.profileParquet(ctx, path)
	} else {
		p, err = r.profileCSV(ctx, src, path)
	}
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.profiles) >= profilesKept {
		clear(r.profiles)
	}
	r.profiles[key] = p
	return p, nil
}

func count(ctx context.Context, conn *sql.Conn, from string) (int64, error) {
	var rows int64
	if err := conn.QueryRowContext(ctx, "SELECT count(*) FROM "+from).Scan(&rows); err != nil {
		return 0, fmt.Errorf("count the rows of a data file: %w", err)
	}
	return rows, nil
}
