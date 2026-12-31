package geofile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	// The driver of SQLite, a GeoPackage being a database of it.
	_ "modernc.org/sqlite"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/duck"
)

// geoPackage reads the feature and attribute tables of a GeoPackage by the one driver of GDAL. Views
// and virtual tables are not layers: nothing is computed of what the file declares.
type geoPackage struct{ data *datafile.Reader }

func (geoPackage) name() string { return "geopackage" }

// shared: the questions asked to DuckDB take their places themselves.
func (geoPackage) shared() bool { return true }

const packageLayers = `SELECT c.table_name FROM gpkg_contents c
WHERE c.data_type IN ('features', 'attributes')
AND EXISTS (SELECT 1 FROM sqlite_master m WHERE m.type = 'table' AND lower(m.name) = lower(c.table_name)
	AND upper(m.sql) NOT LIKE 'CREATE VIRTUAL%')`

func (g geoPackage) layers(ctx context.Context, path string) ([]Layer, error) {
	found, err := packageNames(ctx, path)
	if err == nil && len(found) == 0 {
		err = errors.New("the GeoPackage holds no table")
	}
	if err != nil {
		return nil, broken(ctx, err)
	}
	layers := make([]Layer, len(found))
	for i, name := range found {
		layers[i] = Layer{Name: name, at: i}
		if err := packageOpening(path, name).describe(ctx, g.data, &layers[i]); err != nil {
			return nil, err
		}
	}
	return layers, nil
}

func (g geoPackage) rows(ctx context.Context, path string, layer Layer, visit func([]any) error) error {
	return packageOpening(path, layer.Name).read(ctx, g.data, layer, visit)
}

func packageOpening(path, layer string) opening {
	return opening{source: "ST_Read(" + duck.Literal(path) + ", layer := " + duck.Literal(layer) +
		", allowed_drivers := ['GPKG'])"}
}

// listed names the layers, by SQLite, read only.
func packageNames(ctx context.Context, path string) (_ []string, err error) {
	address := url.URL{Scheme: "file", Path: path,
		RawQuery: "mode=ro&immutable=1&_pragma=trusted_schema(0)&_pragma=query_only(1)"}
	db, err := sql.Open("sqlite", address.String())
	if err != nil {
		return nil, fmt.Errorf("open a GeoPackage: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	rows, err := db.QueryContext(ctx, packageLayers)
	if err != nil {
		return nil, fmt.Errorf("list the layers of a GeoPackage: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var found []string
	for rows.Next() && len(found) < maxLayers {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("read a layer of a GeoPackage: %w", err)
		}
		found = append(found, name)
	}
	return found, rows.Err()
}
