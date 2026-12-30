package tiles

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/schema"
)

const webMercator = "EPSG:3857"

// maxBytes is the most a tile carrying properties weighs; beyond, it is made without them.
const maxBytes = 1 << 20

// projected gives the bounding box, in the projection of a field, of a square of the Web Mercator
// plane, sampled all over so that a curved edge or a pole inside is held.
const projected = `WITH step AS (SELECT i / 32.0 AS s FROM range(33) AS t(i)),
moved AS (
	SELECT ST_Transform(ST_Point($xmin + a.s * ($xmax - $xmin), $ymin + b.s * ($ymax - $ymin)),
		'` + webMercator + `', $crs, always_xy := true) AS p
	FROM step AS a, step AS b)
SELECT bool_and(isfinite(ST_X(p)) AND isfinite(ST_Y(p))), min(ST_X(p)), max(ST_X(p)), min(ST_Y(p)), max(ST_Y(p))
FROM moved`

// flatShape reads a stored geometry without its altitudes: DuckDB reads wrong places where some parts
// have one and others none.
const flatShape = `ST_GeomFromGeoJSON(regexp_replace(%s, '(\[[^\[\],]+,[^\[\],]+),[^\[\],]+\]', '\1]', 'g'))`

// dumped is one row for each part of a geometry collection, which a tile does not hold.
const dumped = `unnest(CASE WHEN ST_GeometryType(%[1]s) = 'GEOMETRYCOLLECTION'
		THEN list_transform(ST_Dump(%[1]s), lambda d: d.geom) ELSE [%[1]s] END)`

// clip is a shape in the coordinates of the tile, NULL when nothing of it shows or it cannot be cut.
const clip = `TRY(ST_AsMVTGeom(%s, ST_Extent(ST_MakeEnvelope($xmin, $ymin, $xmax, $ymax)), %d, %d, true))`

// thinned is the clipped geometry of an object, g. A polygon too thin to be drawn is given as its
// outline, then as a point of what the tile holds of it, so that it does not disappear.
var thinned = fmt.Sprintf(`coalesce(%s, CASE WHEN ST_Dimension(g) = 2 THEN coalesce(%s, %s) END)`,
	clipped("ST_Simplify(g, $unit)"), clipped("ST_Simplify(ST_Boundary(g), $unit)"),
	clipped("TRY(ST_PointOnSurface(ST_Intersection(g, ST_MakeEnvelope($xmin, $ymin, $xmax, $ymax))))"))

func clipped(shape string) string {
	return fmt.Sprintf(clip, shape, extent, buffer)
}

// form is how the objects of a layer are held before being drawn.
type form struct {
	// key names the property giving which record an object is of, held as keyType.
	key, keyType string
	// geometryType holds a geometry, and shape reads it from the column geom.
	geometryType, shape string
}

var (
	// ofRecords are objects read from SQLite: the id of a record, and its GeoJSON as stored.
	ofRecords = form{key: "id", keyType: "VARCHAR", geometryType: "VARCHAR", shape: fmt.Sprintf(flatShape, "geom")}
	// ofRows are objects DuckDB reads: the rank of a row, and its geometry.
	ofRows = form{key: RankProperty, keyType: "BIGINT", geometryType: "GEOMETRY", shape: "ST_Force2D(geom)"}
)

// rendered makes the tile of the objects. Those smaller than a pixel are given as a point, merged by
// cell of the plane; what cannot be projected is left out. The properties of the objects, named p0 and
// on, follow them: a merged one has none.
const rendered = `WITH moved AS (
	SELECT id, n%[6]s, TRY(ST_Transform(CASE WHEN geom IS NULL THEN ST_Point(x, y) ELSE %[5]s END,
		$crs, '` + webMercator + `', always_xy := true)) AS g
	FROM objects),
bounded AS (
	SELECT id, n%[6]s, g, ST_XMin(g) AS x0, ST_XMax(g) AS x1, ST_YMin(g) AS y0, ST_YMax(g) AS y1
	FROM moved WHERE g IS NOT NULL),
finite AS (SELECT * FROM bounded WHERE isfinite(x0) AND isfinite(x1) AND isfinite(y0) AND isfinite(y1)),
drawn AS (
	SELECT id, n%[6]s, g FROM finite WHERE x1 - x0 >= $pixel OR y1 - y0 >= $pixel
	UNION ALL
	SELECT min(id), sum(n)::BIGINT%[7]s, ST_Point(avg((x0 + x1) / 2), avg((y0 + y1) / 2))
	FROM finite WHERE x1 - x0 < $pixel AND y1 - y0 < $pixel
	GROUP BY floor((x0 + x1) / 2 / $cell), floor((y0 + y1) / 2 / $cell)),
parts AS (SELECT id, n%[6]s, %[1]s AS g FROM drawn),
shown AS (SELECT id, n%[6]s, %[2]s AS geom FROM parts),
flat AS (SELECT id, n%[6]s, %[3]s AS _geom FROM shown WHERE geom IS NOT NULL)
SELECT count(*), ST_AsMVT({'_geom': _geom, '%[9]s': id, '` + MergedProperty + `': CASE WHEN n > 1 THEN n END%[8]s},
	$layer, %[4]d, '_geom')
FROM flat WHERE NOT ST_IsEmpty(_geom)`

// queryOf writes the query of a tile of objects of that form, with the columns of its properties: as
// read, as merged, and as named in the tile.
func queryOf(of form, columns, merged, named string) string {
	return fmt.Sprintf(rendered, fmt.Sprintf(dumped, "g"), thinned, fmt.Sprintf(dumped, "geom"), extent,
		of.shape, columns, merged, named, of.key)
}

// render reads the objects of the layer under a tile and makes it, nil when nothing shows.
func render(ctx context.Context, conn *sql.Conn, layer Layer, tile Tile) (_ []byte, err error) {
	crs := crsOf(layer.SRID)
	window, err := windowOf(ctx, conn, crs, tile)
	if err != nil {
		return nil, projectionError("project the tile", layer.SRID, err)
	}
	of := ofRecords
	if layer.Direct != nil {
		of = ofRows
	}
	if _, err := conn.ExecContext(ctx, "CREATE OR REPLACE TEMP TABLE objects (id "+of.keyType+", n BIGINT, geom "+
		of.geometryType+", x DOUBLE, y DOUBLE"+declared(layer)+")"); err != nil {
		return nil, fmt.Errorf("make room for the objects: %w", err)
	}
	defer func() {
		_, dropped := conn.ExecContext(context.WithoutCancel(ctx), "DROP TABLE objects")
		err = errors.Join(err, dropped)
	}()
	if err := fill(ctx, conn, layer, window); err != nil {
		return nil, err
	}
	inexact, err := inexactOf(ctx, conn, layer.Properties)
	if err != nil {
		return nil, err
	}
	content, err := encode(ctx, conn, propertiesQuery(of, layer.Properties, inexact), layer.Name, crs, tile)
	if err != nil || len(content) <= maxBytes || len(layer.Properties) == 0 {
		return content, err
	}
	return encode(ctx, conn, queryOf(of, "", "", ""), layer.Name, crs, tile)
}

// fill puts the objects of the window in their table: read by DuckDB itself, or else taken from the
// source.
func fill(ctx context.Context, conn *sql.Conn, layer Layer, window schema.Window) error {
	if layer.Direct == nil {
		return gather(ctx, conn, layer.Source, window)
	}
	query, args := layer.Direct.Select(window)
	if _, err := conn.ExecContext(ctx, "INSERT INTO objects "+query, args...); err != nil {
		return fmt.Errorf("read the objects: %w", err)
	}
	return nil
}

// crsOf names the projection of an EPSG code.
func crsOf(srid int) string {
	return fmt.Sprintf("EPSG:%d", srid)
}

// projectionError tells an unknown EPSG code apart from the other failures of a conversion.
func projectionError(doing string, srid int, err error) error {
	if strings.Contains(err.Error(), "Could not create projection") {
		return &UnknownProjectionError{SRID: srid}
	}
	return fmt.Errorf("%s: %w", doing, err)
}

// windowOf is what to read of the field for a tile: everything when the tile cannot be projected.
func windowOf(ctx context.Context, conn *sql.Conn, crs string, tile Tile) (schema.Window, error) {
	var window schema.Window
	area, err := project(ctx, conn, crs, tile.buffered())
	if err != nil {
		return window, err
	}
	pixel, err := project(ctx, conn, crs, tile.middle())
	if err != nil {
		return window, err
	}
	window.Area = area
	if pixel != nil {
		window.PixelX, window.PixelY = pixel.XMax-pixel.XMin, pixel.YMax-pixel.YMin
	}
	return window, nil
}

// project is nil when a point of the square has no coordinates in the projection.
func project(ctx context.Context, conn *sql.Conn, crs string, of square) (*schema.Box, error) {
	var finite bool
	var box schema.Box
	err := conn.QueryRowContext(ctx, projected, sql.Named("xmin", of.xmin), sql.Named("ymin", of.ymin),
		sql.Named("xmax", of.xmax), sql.Named("ymax", of.ymax), sql.Named("crs", crs)).
		Scan(&finite, &box.XMin, &box.XMax, &box.YMin, &box.YMax)
	if err != nil || !finite || math.IsNaN(box.XMin+box.XMax+box.YMin+box.YMax) {
		return nil, err
	}
	return &box, nil
}

// gather appends the objects read to the table of the connection.
func gather(ctx context.Context, conn *sql.Conn, source Source, window schema.Window) error {
	return conn.Raw(func(raw any) (err error) {
		connection, ok := raw.(driver.Conn)
		if !ok {
			return errors.New("not a connection of DuckDB")
		}
		appender, err := duckdb.NewAppender(connection, "temp", "main", "objects")
		if err != nil {
			return fmt.Errorf("append the objects: %w", err)
		}
		defer func() { err = errors.Join(err, appender.Close()) }()
		return source(ctx, window, func(object schema.TileObject) error {
			var geometry driver.Value
			if object.Geometry != "" {
				geometry = object.Geometry
			}
			row := []driver.Value{object.ID, object.Count, geometry, object.X, object.Y}
			for _, value := range object.Values {
				row = append(row, value)
			}
			return appender.AppendRow(row...)
		})
	})
}

func encode(ctx context.Context, conn *sql.Conn, query, name, crs string, tile Tile) ([]byte, error) {
	bounds, span := tile.bounds(), tile.span()
	var count int64
	var content []byte
	err := conn.QueryRowContext(ctx, query,
		sql.Named("crs", crs), sql.Named("pixel", span/pixels), sql.Named("cell", schema.MergedPixels*span/pixels),
		sql.Named("unit", span/extent), sql.Named("xmin", bounds.xmin), sql.Named("ymin", bounds.ymin),
		sql.Named("xmax", bounds.xmax), sql.Named("ymax", bounds.ymax), sql.Named("layer", name)).
		Scan(&count, &content)
	if err != nil {
		return nil, fmt.Errorf("make the tile: %w", err)
	}
	if count == 0 {
		return nil, nil
	}
	return content, nil
}
