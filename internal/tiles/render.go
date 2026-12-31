package tiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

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

// clip is a shape in the coordinates of the tile, NULL when nothing of it shows or it cannot be cut.
const clip = `TRY(ST_AsMVTGeom(%s, ST_Extent(ST_MakeEnvelope($xmin, $ymin, $xmax, $ymax)), %d, %d, true))`

// drawn makes the tile of the shapes. Those smaller than a pixel are merged by cell of the plane and
// drawn as what they are, over the box holding them, a pixel at least. The properties of the objects,
// named p0 and on, follow them: a merged one has none.
var drawn = `WITH cells AS (
	SELECT min(id) AS id, sum(n)::BIGINT AS n, max(dimension) AS dimension,
		(min(x0) + max(x1)) / 2 AS x, (min(y0) + max(y1)) / 2 AS y,
		greatest(max(x1) - min(x0), $pixel) / 2 AS w, greatest(max(y1) - min(y0), $pixel) / 2 AS h$merged
	FROM shapes WHERE x0 IS NOT NULL
	GROUP BY floor((x0 + x1) / 2 / $cell), floor((y0 + y1) / 2 / $cell)),
flat AS (
	SELECT id, n$columns, geom AS _geom FROM shapes WHERE x0 IS NULL
	UNION ALL
	SELECT id, n$columns, ` + clipped(`CASE dimension
		WHEN 2 THEN ST_MakeEnvelope(x - w, y - h, x + w, y + h)
		WHEN 1 THEN ST_MakeLine(ST_Point(x - w, y - h), ST_Point(x + w, y + h))
		ELSE ST_Point(x, y) END`) + ` FROM cells)
SELECT count(*), ST_AsMVT({'_geom': _geom, '$key': id, '` + MergedProperty + `': CASE WHEN n > 1 THEN n END$named},
	$layer, ` + strconv.Itoa(extent) + `, '_geom')
FROM flat WHERE NOT ST_IsEmpty(_geom)`

// carried is how the query of a tile writes its properties: their columns as read, as merged, and as
// named in the tile.
type carried struct{ columns, merged, named string }

func queryOf(layer Layer, tile Tile, properties carried) string {
	return written(drawn, layer, tile, "$columns", properties.columns, "$merged", properties.merged,
		"$named", properties.named, "$key", formOf(layer).key)
}

// render reads the objects of the layer under a tile and makes it, nil when nothing shows.
func render(ctx context.Context, conn *sql.Conn, layer Layer, tile Tile) (_ []byte, err error) {
	crs := crsOf(layer.SRID)
	window, err := windowOf(ctx, conn, crs, tile)
	if err != nil {
		return nil, projectionError("project the tile", layer.SRID, err)
	}
	of := formOf(layer)
	if _, err := conn.ExecContext(ctx, "CREATE OR REPLACE TEMP TABLE shapes (id "+of.keyType+
		", n BIGINT, dimension INTEGER, x0 DOUBLE, x1 DOUBLE, y0 DOUBLE, y1 DOUBLE, geom GEOMETRY"+
		declared(layer)+")"); err != nil {
		return nil, fmt.Errorf("make room for the shapes: %w", err)
	}
	defer func() {
		_, dropped := conn.ExecContext(context.WithoutCancel(ctx),
			"DROP TABLE IF EXISTS objects; DROP TABLE shapes")
		err = errors.Join(err, dropped)
	}()
	if err := fill(ctx, conn, layer, window, reduction(of, layer, tile)); err != nil {
		return nil, err
	}
	inexact, err := inexactOf(ctx, conn, layer.Properties)
	if err != nil {
		return nil, err
	}
	content, err := encode(ctx, conn, queryOf(layer, tile, carriedOf(layer.Properties, inexact)))
	if err != nil || len(content) <= maxBytes || len(layer.Properties) == 0 {
		return content, err
	}
	return encode(ctx, conn, queryOf(layer, tile, carried{}))
}

// fill reduces the objects of the window: DuckDB streams those it reads itself, the others are taken
// from the source.
func fill(ctx context.Context, conn *sql.Conn, layer Layer, window schema.Window, reduce string) error {
	columns := "id, n, geom, xmin, ymin, xmax, ymax"
	if layer.Direct == nil {
		create := "CREATE OR REPLACE TEMP TABLE objects (id VARCHAR, n BIGINT, geom VARCHAR, " +
			"xmin DOUBLE, ymin DOUBLE, xmax DOUBLE, ymax DOUBLE" + declared(layer) + ")"
		return gather(ctx, conn, layer.Source, window, create, fmt.Sprintf(reduce, "objects"))
	}
	query, args := layer.Direct.Select(window)
	source := "(" + query + ") AS objects(" + columns + ", dimension" + columnsOf(layer.Properties) + ")"
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(reduce, source), args...); err != nil {
		return fmt.Errorf("make the tile: %w", err)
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

func encode(ctx context.Context, conn *sql.Conn, query string) ([]byte, error) {
	var count int64
	var content []byte
	if err := conn.QueryRowContext(ctx, query).Scan(&count, &content); err != nil {
		return nil, fmt.Errorf("make the tile: %w", err)
	}
	if count == 0 {
		return nil, nil
	}
	return content, nil
}
