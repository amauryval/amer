package tiles

import (
	"context"
	"database/sql"

	"github.com/amauryval/amer/internal/schema"
)

const (
	wgs84 = "EPSG:4326"
	// shownLongitude and shownLatitude bound what a Web Mercator map shows.
	shownLongitude = 180.0
	shownLatitude  = 85.06
)

// unprojected gives the bounding box, in WGS 84, of a box of the projection of a field, sampled all
// over so that a curved edge or a pole inside is held. The points without coordinates are left out.
const unprojected = `WITH step AS (SELECT i / 32.0 AS s FROM range(33) AS t(i)),
moved AS (
	SELECT ST_Transform(ST_Point($xmin + a.s * ($xmax - $xmin), $ymin + b.s * ($ymax - $ymin)),
		$crs, '` + wgs84 + `', always_xy := true) AS p
	FROM step AS a, step AS b),
finite AS (SELECT ST_X(p) AS x, ST_Y(p) AS y FROM moved WHERE isfinite(ST_X(p)) AND isfinite(ST_Y(p)))
SELECT min(x), max(x), min(y), max(y) FROM finite`

// Bounds converts a box of a projection to the degrees of WGS 84 a map shows, nil when none of it
// can be.
func (m *Maker) Bounds(ctx context.Context, srid int, box schema.Box) (*schema.Box, error) {
	db, release, err := m.borrow(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	var xmin, xmax, ymin, ymax sql.NullFloat64
	err = db.QueryRowContext(ctx, unprojected, sql.Named("xmin", box.XMin), sql.Named("ymin", box.YMin),
		sql.Named("xmax", box.XMax), sql.Named("ymax", box.YMax), sql.Named("crs", crsOf(srid))).
		Scan(&xmin, &xmax, &ymin, &ymax)
	if err != nil {
		return nil, projectionError("project the extent", srid, err)
	}
	if !xmin.Valid {
		return nil, nil
	}
	return &schema.Box{
		XMin: clamp(xmin.Float64, shownLongitude), XMax: clamp(xmax.Float64, shownLongitude),
		YMin: clamp(ymin.Float64, shownLatitude), YMax: clamp(ymax.Float64, shownLatitude),
	}, nil
}

func clamp(value, limit float64) float64 {
	return min(max(value, -limit), limit)
}
