package tiles

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/amauryval/amer/internal/schema"
)

// measured gives the measures of a geometry on the ellipsoid of WGS 84, all NULL when a position of it
// has no place on the earth. The spheroid functions of DuckDB read the latitude first.
var measured = `WITH moved AS (
	SELECT ST_Transform(` + fmt.Sprintf(flatShape, "$geometry") + `, $crs, '` + wgs84 + `', always_xy := true) AS g),
told AS (
	SELECT g, ST_FlipCoordinates(g) AS flipped,
		list_transform(ST_Dump(g), lambda d: ST_Dimension(d.geom)) AS held,
		coalesce(abs(ST_XMin(g)) <= 180 AND abs(ST_XMax(g)) <= 180
			AND abs(ST_YMin(g)) <= 90 AND abs(ST_YMax(g)) <= 90, true) AS placed
	FROM moved)
SELECT
	CASE WHEN placed AND list_contains(held, 1) THEN ST_Length_Spheroid(flipped) END,
	CASE WHEN placed AND list_contains(held, 2) THEN ST_Area_Spheroid(flipped) END,
	CASE WHEN placed AND list_contains(held, 2) THEN ST_Perimeter_Spheroid(flipped) END,
	CASE WHEN placed AND ST_GeometryType(g) = 'POINT' THEN ST_X(g) END,
	CASE WHEN placed AND ST_GeometryType(g) = 'POINT' THEN ST_Y(g) END
FROM told`

// Measure measures a GeoJSON geometry of a projection, in its stored form.
func (m *Maker) Measure(ctx context.Context, srid int, geometry string) (schema.Measures, error) {
	db, release, err := m.borrow(ctx)
	if err != nil {
		return schema.Measures{}, err
	}
	defer release()
	var measures schema.Measures
	var longitude, latitude sql.NullFloat64
	err = db.QueryRowContext(ctx, measured, sql.Named("geometry", geometry), sql.Named("crs", crsOf(srid))).
		Scan(&measures.Length, &measures.Area, &measures.Perimeter, &longitude, &latitude)
	if err != nil {
		return schema.Measures{}, projectionError("measure the geometry", srid, err)
	}
	if longitude.Valid {
		measures.Position = &[2]float64{longitude.Float64, latitude.Float64}
	}
	return measures, nil
}
