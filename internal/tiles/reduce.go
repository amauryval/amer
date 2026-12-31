package tiles

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

// form is how the objects of a layer are read before being reduced.
type form struct {
	// key names the property giving which record an object is of, held as keyType.
	key, keyType string
	// shape reads a geometry from the column geom, and dimension is that of an object without one.
	shape, dimension string
}

// formOf is that of the objects of a layer. Those DuckDB reads are the rank of a row and its
// geometry, the others the id of a record and its GeoJSON as stored.
func formOf(layer Layer) form {
	if layer.Direct != nil {
		return form{key: RankProperty, keyType: "BIGINT", shape: "ST_Force2D(geom)", dimension: "dimension"}
	}
	dimension := "0"
	switch layer.Shape {
	case schema.PolygonShape:
		dimension = "2"
	case schema.LineStringShape:
		dimension = "1"
	}
	return form{key: "id", keyType: "VARCHAR", shape: fmt.Sprintf(flatShape, "geom"), dimension: dimension}
}

// grid is the step, in units of the tile, of the plane every vertex is moved to: a quarter of a pixel,
// which the eye does not see. It is the same for all, so that neighbours keep their shared border.
const grid = extent / pixels / 4

// thinned is the clipped geometry of an object, g. A polygon too thin to be drawn is widened to a
// pixel around its outline. A short line in a larger collection needs its own pixel after
// splitting. Keep it separate so it does not add a second record to a merged cell.
var thinned = fmt.Sprintf(`coalesce(%s, CASE
	WHEN ST_Dimension(g) = 2 THEN %s
	WHEN ST_Dimension(g) = 1 AND ST_XMax(g) - ST_XMin(g) < $pixel AND ST_YMax(g) - ST_YMin(g) < $pixel
	THEN %s END)`,
	clipped("ST_ReducePrecision(g, $grid)"), clipped("ST_Buffer(ST_Simplify(ST_Boundary(g), $grid), $pixel / 2, 2)"),
	clipped(`ST_MakeLine(
		ST_Point((ST_XMin(g) + ST_XMax(g) - $pixel) / 2, (ST_YMin(g) + ST_YMax(g) - $pixel) / 2),
		ST_Point((ST_XMin(g) + ST_XMax(g) + $pixel) / 2, (ST_YMin(g) + ST_YMax(g) + $pixel) / 2))`))

func clipped(shape string) string {
	return fmt.Sprintf(clip, shape, extent, buffer)
}

// reduced keeps of each object what its tile needs, so that the whole geometries are not held: the
// box and the dimension of one smaller than a pixel or already merged, or else the clipped geometry
// of each of its parts. What cannot be projected is left out.
const reduced = `WITH moved AS (
	SELECT id, n, geom IS NULL AS bare, %[3]s AS given, CASE WHEN geom IS NOT NULL THEN %[2]s END AS read,
		xmin, ymin, xmax, ymax%[4]s
	FROM %%s),
projected AS (
	SELECT id, n, CASE WHEN bare THEN given ELSE ST_Dimension(read) END AS dimension,
		TRY(ST_Transform(CASE WHEN n > 1 OR bare THEN ST_MakeEnvelope(xmin, ymin, xmax, ymax) ELSE read END,
			$crs, '` + webMercator + `', always_xy := true)) AS g%[4]s
	FROM moved),
bounded AS (
	SELECT id, n, dimension, g, ST_XMin(g) AS x0, ST_XMax(g) AS x1, ST_YMin(g) AS y0, ST_YMax(g) AS y1%[4]s
	FROM projected WHERE g IS NOT NULL),
sized AS (
	SELECT *, n > 1 OR (x1 - x0 < $pixel AND y1 - y0 < $pixel) AS small
	FROM bounded WHERE isfinite(x0) AND isfinite(x1) AND isfinite(y0) AND isfinite(y1)),
parted AS (
	SELECT id, n, dimension, small, x0, x1, y0, y1%[4]s,
		unnest(CASE WHEN small THEN [NULL::GEOMETRY] WHEN ST_GeometryType(g) = 'GEOMETRYCOLLECTION'
			THEN list_transform(ST_Dump(g), lambda d: d.geom) ELSE [g] END) AS g
	FROM sized)
INSERT INTO shapes
SELECT id, n, dimension, CASE WHEN small THEN x0 END, x1, y0, y1, CASE WHEN NOT small THEN %[1]s END%[4]s
FROM parted`

// written gives a statement the values of a tile of a layer in place of their names: the statement of
// a source has arguments of its own, and DuckDB takes the name of a tile as a constant only. All is
// replaced at once, more included: a name holding another one stays as it is.
func written(statement string, layer Layer, tile Tile, more ...string) string {
	bounds, span := tile.bounds(), tile.span()
	number := func(value float64) string { return "'" + strconv.FormatFloat(value, 'g', -1, 64) + "'::DOUBLE" }
	return strings.NewReplacer(append(more, "$crs", duck.Literal(crsOf(layer.SRID)), "$layer", duck.Literal(layer.Name),
		"$pixel", number(span/pixels), "$grid", number(grid*span/extent), "$cell", number(schema.MergedPixels*span/pixels),
		"$xmin", number(bounds.xmin), "$ymin", number(bounds.ymin),
		"$xmax", number(bounds.xmax), "$ymax", number(bounds.ymax))...).Replace(statement)
}

// reduction is the statement reducing the objects of a source, given with fmt, into the table of the
// shapes.
func reduction(of form, layer Layer, tile Tile) string {
	return written(fmt.Sprintf(reduced, thinned, of.shape, of.dimension, columnsOf(layer.Properties)), layer, tile)
}
