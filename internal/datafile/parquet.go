package datafile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

const (
	wgs84SRID = 4326
	// rowNumber is the column read_parquet numbers the rows with.
	rowNumber    = "file_row_number"
	geometryType = "GEOMETRY"
)

func parquet(path string, numbered bool) string {
	return fmt.Sprintf("read_parquet(%s, hive_partitioning = false, %s = %t)", duck.Literal(path), rowNumber,
		numbered)
}

// profileParquet reads the columns a Parquet says, with the spatial extension when it holds geometries.
func (r *Reader) profileParquet(ctx context.Context, path string) (*profile, error) {
	p := &profile{}
	var geo string
	var names, kinds []string
	err := r.read(ctx, r.plain, func(ctx context.Context, conn *sql.Conn) (err error) {
		if geo, err = geoMetadata(ctx, conn, path); err != nil {
			return err
		}
		if names, kinds, err = described(ctx, conn, path); err != nil {
			return err
		}
		p.rows, err = count(ctx, conn, parquet(path, false))
		return err
	})
	if err != nil {
		return nil, err
	}
	p.spatial = geo != "" || slices.ContainsFunc(kinds, isGeometry)
	if p.spatial {
		// Asked so that a missing extension is told before anything is answered.
		if err := r.read(ctx, r.spatial, func(context.Context, *sql.Conn) error { return nil }); err != nil {
			return nil, err
		}
	}
	projections, boxes := projectionsOf(geo), boxesOf(geo)
	for i, name := range names {
		found, typed := parquetColumn(duck.Identifier(name), kinds[i])
		one := column{name: name, kind: kinds[i], found: found, typed: typed}
		if found == schema.Geometry {
			one.srid = json.RawMessage("null")
			if srid, known := projections[name]; known {
				one.srid = json.RawMessage(strconv.Itoa(srid))
			}
			if one.box, err = r.boxHeld(ctx, path, boxes[name]); err != nil {
				return nil, err
			}
		}
		p.columns = append(p.columns, one)
	}
	return p, nil
}

func isGeometry(kind string) bool {
	return strings.HasPrefix(kind, geometryType)
}

func geoMetadata(ctx context.Context, conn *sql.Conn, path string) (string, error) {
	var geo string
	err := conn.QueryRowContext(ctx, "SELECT decode(value) FROM parquet_kv_metadata("+duck.Literal(path)+
		") WHERE key = 'geo'::BLOB LIMIT 1").Scan(&geo)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the metadata of a Parquet: %w", err)
	}
	return geo, nil
}

func described(ctx context.Context, conn *sql.Conn, path string) (names, kinds []string, _ error) {
	err := scan(ctx, conn, 2, func(row []any) {
		name, _ := row[0].(string)
		kind, _ := row[1].(string)
		names, kinds = append(names, name), append(kinds, kind)
	}, "SELECT column_name, column_type FROM (DESCRIBE SELECT * FROM "+parquet(path, false)+")")
	return names, kinds, err
}

// projectionsOf reads the EPSG code of the geometry columns a GeoParquet tells, those without one left
// out. A column saying no CRS is in OGC:CRS84, so 4326.
func projectionsOf(geo string) map[string]int {
	var metadata struct {
		Columns map[string]map[string]json.RawMessage `json:"columns"`
	}
	projections := map[string]int{}
	if json.Unmarshal([]byte(geo), &metadata) != nil {
		return projections
	}
	for name, told := range metadata.Columns {
		crs, given := told["crs"]
		if !given {
			projections[name] = wgs84SRID
			continue
		}
		if srid, known := epsgOf(crs); known {
			projections[name] = srid
		}
	}
	return projections
}

type authority struct {
	Authority string `json:"authority"`
	Code      any    `json:"code"`
}

// epsgOf reads the code of a CRS written in PROJJSON.
func epsgOf(crs json.RawMessage) (int, bool) {
	var told struct {
		ID  authority   `json:"id"`
		IDs []authority `json:"ids"`
	}
	if json.Unmarshal(crs, &told) != nil {
		return 0, false
	}
	for _, id := range append(told.IDs, told.ID) {
		code := fmt.Sprint(id.Code)
		switch {
		case id.Authority == "OGC" && code == "CRS84":
			return wgs84SRID, true
		case id.Authority == "EPSG":
			srid, err := strconv.Atoi(code)
			return srid, err == nil
		}
	}
	return 0, false
}
