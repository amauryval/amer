package datafile

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// CodeUnknownSRID is a geometry whose projection the file does not tell by an EPSG code.
const CodeUnknownSRID = "unknown_srid"

// longestText is the most characters of a text an object of a tile carries.
const longestText = 200

// Tiled is what the tiles of a geometry column of a file are made of, under the filters asked.
type Tiled struct {
	Content    string // the identifier of the content, which never changes
	Column     string
	SRID       int
	Properties []schema.TileProperty
	// Key is the same for two reads of the same rows of a content.
	Key string
	// Lend gives a connection to ask Select on, one of the readings of the files.
	Lend func(ctx context.Context, ask func(context.Context, *sql.Conn) error) error
	// Select gives the objects of a window: id, the rank of the row, n, geom, xmin, ymin, xmax, ymax,
	// dimension and the properties.
	Select func(window schema.Window) (string, []any)
	// Extent counts the rows having a geometry and gives the box holding them, nil without any.
	Extent func(ctx context.Context) (int64, *schema.Box, error)
}

// Tiled checks what is asked of the tiles of a column, ErrNotFound when the file has no such geometry.
func (r *Reader) Tiled(ctx context.Context, src Source, name string, params url.Values) (_ Tiled, err error) {
	defer r.vanished(src, &err)
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return Tiled{}, err
	}
	at := slices.IndexFunc(p.columns, func(c column) bool { return c.name == name && c.found == schema.Geometry })
	if at < 0 {
		return Tiled{}, store.ErrNotFound
	}
	var srid int
	if json.Unmarshal(p.columns[at].srid, &srid) != nil || srid <= 0 {
		return Tiled{}, &Failure{Code: CodeUnknownSRID}
	}
	types := p.typesInForce(src, nil)
	fields := p.fields(types)
	conditions, properties, problems := rules.ParseTileListing(fields, params)
	if problems != nil {
		return Tiled{}, &store.InvalidError{Problems: problems}
	}
	path, err := r.readable(ctx, src, p)
	if err != nil {
		return Tiled{}, err
	}
	rows := p.tileRows(path, types, at, conditions, properties)
	tiled := Tiled{Content: src.Content, Column: name, SRID: srid, Select: rows.objects, Key: keyOf(name, conditions)}
	for _, property := range properties {
		tiled.Properties = append(tiled.Properties, schema.TileProperty{Name: property.Name, Type: property.Type})
	}
	engine := r.engineOf(p)
	tiled.Lend = func(ctx context.Context, ask func(context.Context, *sql.Conn) error) (err error) {
		defer r.vanished(src, &err)
		return r.read(ctx, engine, ask)
	}
	tiled.Extent = func(ctx context.Context) (int64, *schema.Box, error) {
		var count int64
		var box *schema.Box
		err := tiled.Lend(ctx, func(ctx context.Context, conn *sql.Conn) (err error) {
			count, box, err = rows.extent(ctx, conn)
			return err
		})
		return count, box, err
	}
	return tiled, nil
}

// keyOf is the digest of the column and of the filters.
func keyOf(name string, conditions []rules.Condition) string {
	parts := []string{name}
	for _, condition := range conditions {
		parts = append(parts, condition.Canonical())
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// tileRows is the question of the rows a tile is made of. source reads them once, under names of its
// own: r the rank, g the geometry, c0… the columns, and x0, x1, y0, y1 the edges.
type tileRows struct {
	source, conditions, properties, merged string
	args                                   []any
}

func (p *profile) tileRows(path string, types []schema.Type, geometry int, conditions []rules.Condition,
	properties []*schema.Field,
) tileRows {
	kinds, values := p.read(types)
	alias := map[string]string{}
	columns := make([]string, len(p.columns))
	for i, one := range p.columns {
		alias[one.name] = fmt.Sprintf("c%d", i)
		columns[i] = values[i] + " AS " + alias[one.name]
	}
	rank, numbered := p.rank()
	columns = append(columns, rank+" AS r", values[geometry]+" AS g")
	edged := box{"ST_XMin(" + values[geometry] + ")", "ST_YMin(" + values[geometry] + ")",
		"ST_XMax(" + values[geometry] + ")", "ST_YMax(" + values[geometry] + ")"}
	if held := p.columns[geometry].box; held != nil {
		edged = *held
	}
	columns = append(columns, edged[0]+" AS x0", edged[1]+" AS y0", edged[2]+" AS x1", edged[3]+" AS y1")
	var filtered question
	rows := tileRows{source: "WITH source AS NOT MATERIALIZED (SELECT " + strings.Join(columns, ", ") + " FROM " +
		p.from(path, numbered, kinds) + ") "}
	rows.conditions = filtered.where(conditions, alias)
	rows.args = filtered.args
	for _, property := range properties {
		value := alias[property.Name]
		switch property.Type {
		case schema.Date, schema.Instant:
			value = shown(value, property.Type)
		case schema.Text:
			value = fmt.Sprintf("nullif(left(%s, %d), '')", value, longestText)
		}
		rows.properties += ", " + value
		rows.merged += ", CASE WHEN count(*) = 1 THEN any_value(" + value + ") END"
	}
	return rows
}

// rank numbers the rows from 1 in the order of the file, numbered saying the file is asked for the
// numbers of DuckDB, a column of which may bear their name.
func (p *profile) rank() (rank string, numbered bool) {
	taken := slices.ContainsFunc(p.columns, func(c column) bool { return strings.EqualFold(c.name, rowNumber) })
	if p.csv != nil || taken {
		return "row_number() OVER ()", false
	}
	return rowNumber + " + 1", true
}

// matching is the condition of the rows asked having a geometry of finite edges, and more.
func (t tileRows) matching(more ...string) string {
	all := append([]string{"isfinite(x0) AND isfinite(y0) AND isfinite(x1) AND isfinite(y1)"}, more...)
	if t.conditions == "" {
		return " FROM source WHERE " + strings.Join(all, " AND ")
	}
	return " FROM source" + t.conditions + " AND " + strings.Join(all, " AND ")
}

// objects gives the rows of the window, those smaller than a pixel merged by cell from their edges
// and dimensions, as SQLite does those of a table.
func (t tileRows) objects(window schema.Window) (string, []any) {
	var area []string
	var bounds []any
	if asked := window.Area; asked != nil {
		area = []string{"x1 >= ? AND x0 <= ? AND y1 >= ? AND y0 <= ?"}
		bounds = []any{asked.XMin, asked.XMax, asked.YMin, asked.YMax}
	}
	whole := "SELECT r, 1, g, 0, 0, 0, 0, 0" + t.properties
	if window.PixelX <= 0 || window.PixelY <= 0 {
		return t.source + whole + t.matching(area...), slices.Concat(t.args, bounds)
	}
	size := []any{window.PixelX, window.PixelY}
	merged := "SELECT min(r), count(*), NULL, min(x0), min(y0), max(x1), max(y1), max(ST_Dimension(g))" +
		t.merged + t.matching(append(area, "x1 - x0 < ? AND y1 - y0 < ?")...) + " GROUP BY floor(x0 / ?), floor(y0 / ?)"
	large := whole + t.matching(append(area, "(x1 - x0 >= ? OR y1 - y0 >= ?)")...)
	return t.source + merged + " UNION ALL " + large, slices.Concat(t.args, bounds, size,
		[]any{schema.MergedPixels * window.PixelX, schema.MergedPixels * window.PixelY}, t.args, bounds, size)
}

func (t tileRows) extent(ctx context.Context, conn *sql.Conn) (int64, *schema.Box, error) {
	var count int64
	var xmin, xmax, ymin, ymax sql.NullFloat64
	err := conn.QueryRowContext(ctx, t.source+"SELECT count(*), min(x0), max(x1), min(y0), max(y1)"+t.matching(),
		t.args...).Scan(&count, &xmin, &xmax, &ymin, &ymax)
	if err != nil {
		return 0, nil, fmt.Errorf("read the extent of a data file: %w", err)
	}
	if count == 0 {
		return 0, nil, nil
	}
	return count, &schema.Box{XMin: xmin.Float64, XMax: xmax.Float64, YMin: ymin.Float64, YMax: ymax.Float64}, nil
}
