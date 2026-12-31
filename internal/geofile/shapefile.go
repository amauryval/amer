package geofile

import (
	"archive/zip"
	"context"
	"errors"
	"path/filepath"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/duck"
)

// shapefile reads the Shapefiles of an archive, a layer each, by the one driver of GDAL.
type shapefile struct {
	data     *datafile.Reader
	archived *archives
}

func (*shapefile) name() string { return "shapefile" }

// shared: the questions asked to DuckDB take their places themselves.
func (*shapefile) shared() bool { return true }

// open takes the files of one layer out, checked, and reads them.
func (s *shapefile) open(ctx context.Context, one shape, read func(opening) error) (err error) {
	var main string
	var recoded recoding
	leave := func() error { return nil }
	defer func() { err = errors.Join(err, leave()) }()
	err = placed(ctx, s.data, func(ctx context.Context) error {
		taken, left, err := s.archived.take(ctx, one)
		if err != nil {
			return err
		}
		main, leave = taken, left
		recoded, err = checkShapefile(filepath.Dir(main))
		return err
	})
	if err != nil {
		return broken(ctx, err)
	}
	source := "ST_Read(" + duck.Literal(main) + ", allowed_drivers := ['ESRI Shapefile'])"
	return read(opening{source: source, geometry: geometryColumn, recoded: recoded})
}

func (s *shapefile) each(ctx context.Context, path string, visit func(int, shape) error) (err error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return datafile.Unreadable(datafile.ReasonContent, err)
	}
	defer func() { err = errors.Join(err, archive.Close()) }()
	shapes, err := s.archived.shapes(&archive.Reader)
	if err != nil {
		return broken(ctx, err)
	}
	for i, one := range shapes {
		if err := visit(i, one); err != nil {
			return err
		}
	}
	return nil
}

func (s *shapefile) layers(ctx context.Context, path string) ([]Layer, error) {
	var layers []Layer
	err := s.each(ctx, path, func(at int, one shape) error {
		layer := Layer{Name: one.name, at: at}
		err := s.open(ctx, one, func(o opening) error { return o.describe(ctx, s.data, &layer) })
		layers = append(layers, layer)
		return err
	})
	return layers, err
}

func (s *shapefile) rows(ctx context.Context, path string, layer Layer, visit func([]any) error) error {
	return s.each(ctx, path, func(at int, one shape) error {
		if at != layer.at {
			return nil
		}
		return s.open(ctx, one, func(o opening) error { return o.read(ctx, s.data, layer, visit) })
	})
}
