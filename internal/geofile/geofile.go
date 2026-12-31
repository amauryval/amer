// Package geofile reads a GeoJSON, a GeoPackage, a KML or a zipped Shapefile as the
// layers of a table to import, the format being told by the content alone.
package geofile

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	pathLayer = "layer"
	pathSize  = "size"
	// importDirectory holds, in the cache, what is taken out of the archives being read.
	importDirectory = "import"
	describedKept   = 256
)

// Contents says where the contents are, which are opened by their identifier alone.
type Contents interface {
	Path(id string) (string, error)
	Cache() string
}

// format reads the contents of one geographic format.
type format interface {
	name() string
	// shared reports whether the reading takes a place of the data files by itself.
	shared() bool
	layers(ctx context.Context, path string) ([]Layer, error)
	// rows visits the rows of a layer in the order of the file, their values in that of its columns.
	rows(ctx context.Context, path string, layer Layer, visit func([]any) error) error
}

// Reader reads the files to import: the data files by datafile, the geographic ones by itself.
type Reader struct {
	data     *datafile.Reader
	contents Contents
	work     string
	archived *archives
	logger   *slog.Logger

	mu    sync.Mutex
	known map[string]*described
}

// New creates a reader, removing what a stop left of the archives opened. maxBytes is the size of the
// largest file sent, which bounds an archive once opened.
func New(data *datafile.Reader, contents Contents, room datafile.Room, maxBytes func() int64,
	logger *slog.Logger,
) (*Reader, error) {
	work := filepath.Join(contents.Cache(), importDirectory)
	if err := os.RemoveAll(work); err != nil {
		return nil, fmt.Errorf("remove what was left of the imports: %w", err)
	}
	return &Reader{
		data: data, contents: contents, work: work, logger: logger,
		archived: &archives{work: work, room: room, maxBytes: maxBytes},
		known:    map[string]*described{},
	}, nil
}

// Columns gives the columns of a data file, or of the layer asked of a geographic one.
func (r *Reader) Columns(ctx context.Context, src datafile.Source, tried map[string]schema.Type) (datafile.Table, error) {
	if isData(src) {
		if err := noLayer(src); err != nil {
			return datafile.Table{}, err
		}
		return r.data.Columns(ctx, src, tried)
	}
	_, _, layer, err := r.chosen(ctx, src)
	if err != nil {
		return datafile.Table{}, err
	}
	return layer.table(), nil
}

// Stream reads every row of the file, or of its layer, as datafile.Reader does.
func (r *Reader) Stream(ctx context.Context, src datafile.Source, wanted []datafile.Wanted,
	visit func(rank int64, values []any) error,
) error {
	if isData(src) {
		if err := noLayer(src); err != nil {
			return err
		}
		return r.data.Stream(ctx, src, wanted, visit)
	}
	f, path, layer, err := r.chosen(ctx, src)
	if err != nil {
		return err
	}
	picked, err := layer.pick(wanted)
	if err != nil {
		return err
	}
	var rank int64
	var stopped error
	err = r.placed(ctx, f, func(ctx context.Context) error {
		return f.rows(ctx, path, layer, func(row []any) error {
			rank++
			stopped = visit(rank, picked.of(row))
			return stopped
		})
	})
	if stopped != nil {
		return stopped
	}
	return r.told(ctx, f, err)
}

// placed runs a reading in one of the places of the readings of a whole file.
func (r *Reader) placed(ctx context.Context, f format, read func(context.Context) error) error {
	if f.shared() {
		return read(ctx)
	}
	ctx, release, err := r.data.Place(ctx)
	if err != nil {
		return err
	}
	defer release()
	return read(ctx)
}

// told says of a failure of a reading whether the file is the cause.
func (r *Reader) told(ctx context.Context, f format, err error) error {
	var failed *datafile.Failure
	var invalid *store.InvalidError
	var system *fs.PathError
	switch {
	case err == nil, f.shared(), errors.As(err, &failed), errors.As(err, &invalid), errors.As(err, &system),
		errors.Is(err, disk.ErrFull), errors.Is(err, datafile.ErrUnavailable):
		return err
	case ctx.Err() != nil:
		return ctx.Err()
	default:
		return datafile.Unreadable(datafile.ReasonContent, err)
	}
}

func isData(src datafile.Source) bool {
	return src.Type == files.TypeCSV || src.Type == files.TypeParquet
}

func noLayer(src datafile.Source) error {
	if src.Layer == "" {
		return nil
	}
	var problems schema.Problems
	problems.Unknown(pathLayer)
	return &store.InvalidError{Problems: problems}
}

// chosen is the layer a source asks, and what reads it.
func (r *Reader) chosen(ctx context.Context, src datafile.Source) (format, string, Layer, error) {
	found, err := r.describe(ctx, src)
	if err != nil {
		return nil, "", Layer{}, err
	}
	var problems schema.Problems
	if src.Layer == "" && len(found.layers) > 1 {
		problems.Add(pathLayer, schema.CodeRequired, nil)
		return nil, "", Layer{}, &store.InvalidError{Problems: problems}
	}
	at := slices.IndexFunc(found.layers, func(l Layer) bool { return l.Name == src.Layer || src.Layer == "" })
	if at < 0 {
		problems.Unknown(pathLayer)
		return nil, "", Layer{}, &store.InvalidError{Problems: problems}
	}
	return found.format, found.path, found.layers[at], nil
}
