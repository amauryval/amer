package geofile

import (
	"context"
	"errors"
	"slices"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
)

// Column is one column of a layer.
type Column struct {
	Name string      `json:"name"`
	Type schema.Type `json:"type"`
	rank int         // among those DuckDB gives of the file, from 1
}

// Layer is one table a geographic file holds.
type Layer struct {
	Name    string   `json:"name"`
	Rows    int64    `json:"rows"`
	Columns []Column `json:"columns"`
	// SRID is the EPSG code of the geometries, null when the file tells none.
	SRID *int `json:"srid"`
	at   int  // its rank among what the content holds
}

// File is the layers of a geographic file.
type File struct {
	Format string  `json:"format"`
	Layers []Layer `json:"layers"`
}

type described struct {
	format format
	path   string
	layers []Layer
}

// Layers gives the layers of a geographic file.
func (r *Reader) Layers(ctx context.Context, src datafile.Source) (File, error) {
	found, err := r.describe(ctx, src)
	if err != nil {
		return File{}, err
	}
	return File{Format: found.format.name(), Layers: found.layers}, nil
}

// describe finds the format and the layers of a content, which never changes.
func (r *Reader) describe(ctx context.Context, src datafile.Source) (*described, error) {
	if src.Type == "" || isData(src) {
		return nil, datafile.Unreadable(datafile.ReasonFormat, nil)
	}
	path, err := r.contents.Path(src.Content)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	known := r.known[src.Content]
	r.mu.Unlock()
	if known != nil {
		return known, nil
	}
	f, err := r.formatOf(path)
	if err != nil {
		return nil, err
	}
	layers, err := r.listed(ctx, f, path)
	if err != nil {
		return nil, r.told(ctx, f, err)
	}
	found := &described{format: f, path: path, layers: layers}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.known) >= describedKept {
		clear(r.known)
	}
	r.known[src.Content] = found
	return found, nil
}

// listed reads the layers within the time of a reading.
func (r *Reader) listed(ctx context.Context, f format, path string) (layers []Layer, err error) {
	err = r.placed(ctx, f, func(ctx context.Context) error {
		if f.shared() {
			layers, err = f.layers(ctx, path)
			return err
		}
		bounded, stop := context.WithTimeout(ctx, datafile.ReadingWait)
		defer stop()
		layers, err = f.layers(bounded, path)
		if err != nil && ctx.Err() == nil && errors.Is(bounded.Err(), context.DeadlineExceeded) {
			return &datafile.Failure{Code: datafile.CodeTooLong}
		}
		return err
	})
	return layers, err
}

// table is a layer as the copies see a file.
func (l Layer) table() datafile.Table {
	table := datafile.Table{Rows: l.Rows, Columns: make([]datafile.Column, len(l.Columns))}
	for i, one := range l.Columns {
		table.Columns[i] = datafile.Column{Name: one.Name, Type: one.Type, Found: one.Type}
		if one.Type == schema.Geometry {
			table.Columns[i].SRID = sridDocument(l.SRID)
		}
	}
	return table
}

func (l Layer) column(name string) int {
	return slices.IndexFunc(l.Columns, func(c Column) bool { return c.Name == name })
}
