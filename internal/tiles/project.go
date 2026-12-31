package tiles

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/schema"
)

const (
	// projecting is how many answers are converted at once, apart from the tiles being made, and
	// projectingEach how many of one caller.
	projecting, projectingEach = 8, 2
	// degreeDecimals and lengthDecimals keep a millimetre in an angle and in a length.
	degreeDecimals, lengthDecimals = 9, 3
)

const projectedPoints = `SELECT i, ST_X(p), ST_Y(p) FROM (
	SELECT i, TRY(ST_Transform(ST_Point(x, y), $from, $to, always_xy := true)) AS p FROM points)`

// Project converts the geometries of an answer to the projection asked, in one question for each
// projection they come from. No caller waits for the answers of another.
func (m *Maker) Project(ctx context.Context, caller string, to *schema.Projection) (err error) {
	release, err := m.projects.Take(ctx, caller)
	if err != nil {
		return err
	}
	defer release()
	db, done, err := m.borrow(ctx)
	if err != nil {
		return err
	}
	defer done()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("take a connection of DuckDB: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	decimals, err := m.decimals(ctx, conn, to.SRID)
	if err != nil {
		return err
	}
	bySource := map[int][]*schema.Projected{}
	for _, geometry := range to.Geometries {
		bySource[geometry.From] = append(bySource[geometry.From], geometry)
	}
	for from, geometries := range bySource {
		if _, err := m.decimals(ctx, conn, from); err != nil {
			return err
		}
		if err := convert(ctx, conn, geometries, from, to.SRID, decimals); err != nil {
			return err
		}
	}
	return nil
}

// definition is what tells the unit of a projection in its PROJJSON: that of its first axis, in the
// first of its components when it is made of several.
type definition struct {
	CoordinateSystem *struct {
		Axis []struct {
			Unit json.RawMessage `json:"unit"`
		} `json:"axis"`
	} `json:"coordinate_system"`
	Components []definition `json:"components"`
	Source     *definition  `json:"source_crs"`
}

func (d definition) angular() bool {
	switch {
	case d.CoordinateSystem != nil && len(d.CoordinateSystem.Axis) > 0:
		unit := d.CoordinateSystem.Axis[0].Unit
		var named struct {
			Type string `json:"type"`
		}
		return string(unit) == `"degree"` || json.Unmarshal(unit, &named) == nil && named.Type == "AngularUnit"
	case len(d.Components) > 0:
		return d.Components[0].angular()
	default:
		return d.Source != nil && d.Source.angular()
	}
}

// decimals are those of the coordinates of a projection, kept once asked.
func (m *Maker) decimals(ctx context.Context, conn *sql.Conn, srid int) (int, error) {
	if known, ok := m.units.Load(srid); ok {
		return known.(int), nil
	}
	var written string
	err := conn.QueryRowContext(ctx,
		"SELECT projjson::VARCHAR FROM duckdb_coordinate_systems() WHERE crs_name = ?", crsOf(srid)).Scan(&written)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, &UnknownProjectionError{SRID: srid}
	}
	if err != nil {
		return 0, fmt.Errorf("read the projection: %w", err)
	}
	var read definition
	if err := json.Unmarshal([]byte(written), &read); err != nil {
		return 0, fmt.Errorf("read the definition of the projection: %w", err)
	}
	decimals := lengthDecimals
	if read.angular() {
		decimals = degreeDecimals
	}
	m.units.Store(srid, decimals)
	return decimals, nil
}

// convert moves the positions of the geometries, DuckDB being given x and y alone: it reads wrong
// places where some parts have an altitude and others none.
func convert(ctx context.Context, conn *sql.Conn, geometries []*schema.Projected, from, to, decimals int) (err error) {
	var positions [][2]float64
	ends := make([]int, len(geometries))
	read := make([]bool, len(geometries))
	for i, geometry := range geometries {
		own, ok := geometry.Positions()
		read[i] = ok
		positions = append(positions, own...)
		ends[i] = len(positions)
	}
	if err := move(ctx, conn, positions, from, to); err != nil {
		return err
	}
	start := 0
	for i, geometry := range geometries {
		if read[i] {
			if err := geometry.Write(positions[start:ends[i]], decimals); err != nil {
				return fmt.Errorf("write a geometry: %w", err)
			}
		}
		start = ends[i]
	}
	return nil
}

// move converts the positions in place, one without a place becoming NaN.
func move(ctx context.Context, conn *sql.Conn, positions [][2]float64, from, to int) (err error) {
	if len(positions) == 0 {
		return nil
	}
	if _, err := conn.ExecContext(ctx, "CREATE OR REPLACE TEMP TABLE points (i BIGINT, x DOUBLE, y DOUBLE)"); err != nil {
		return fmt.Errorf("make room for the positions: %w", err)
	}
	defer func() {
		_, dropped := conn.ExecContext(context.WithoutCancel(ctx), "DROP TABLE points")
		err = errors.Join(err, dropped)
	}()
	if err := appendPoints(conn, positions); err != nil {
		return err
	}
	rows, err := conn.QueryContext(ctx, projectedPoints, sql.Named("from", crsOf(from)), sql.Named("to", crsOf(to)))
	if err != nil {
		return projectionError("project the positions", to, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var at int64
		var x, y sql.NullFloat64
		if err := rows.Scan(&at, &x, &y); err != nil {
			return fmt.Errorf("read a position: %w", err)
		}
		positions[at] = [2]float64{math.NaN(), math.NaN()}
		if x.Valid && y.Valid {
			positions[at] = [2]float64{x.Float64, y.Float64}
		}
	}
	return rows.Err()
}

func appendPoints(conn *sql.Conn, positions [][2]float64) error {
	return conn.Raw(func(raw any) (err error) {
		connection, ok := raw.(driver.Conn)
		if !ok {
			return errors.New("not a connection of DuckDB")
		}
		appender, err := duckdb.NewAppender(connection, "temp", "main", "points")
		if err != nil {
			return fmt.Errorf("append the positions: %w", err)
		}
		defer func() { err = errors.Join(err, appender.Close()) }()
		for at, position := range positions {
			if err := appender.AppendRow(int64(at), position[0], position[1]); err != nil {
				return err
			}
		}
		return nil
	})
}
