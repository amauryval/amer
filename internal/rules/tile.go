package rules

import (
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// TileQuery reads what a tile holds of a geometry field, the filters and the search of a list applied.
type TileQuery struct {
	table, field string
	where        clause // empty without a condition
	SRID         int
	// Key is the same for two queries reading the same records.
	Key string
}

// Tile turns a request into the read of a tile, or returns all that is wrong with it. It is false
// when the view shows no geometry of that name.
func (v *View) Tile(name string, params url.Values) (*TileQuery, []schema.Problem, bool) {
	field := v.byName[name]
	if field == nil || field.Type != schema.Geometry {
		return nil, nil, false
	}
	var p schema.Problems
	a := split(params, &p, true, ParamSearch, ParamSearchIn)
	filters := v.filters(a.filters, &p)
	filters = append(filters, v.search(a.single[ParamSearch], a.single[ParamSearchIn], &p)...)
	if len(p) > 0 {
		return nil, sorted(p), true
	}
	q := &TileQuery{table: v.table, field: field.Name, SRID: field.SRID, Key: v.fingerprint(filters, nil)}
	if conditions := slices.Concat(v.where, filters); len(conditions) > 0 {
		q.where = every(conditions)
	}
	return q, nil, true
}

// Statement reads the objects of the window, its rows being id, count, geometry or NULL, x and y.
// The objects smaller than a pixel are merged by cell, from their boxes alone.
func (q *TileQuery) Statement(window schema.Window) Statement {
	inside, args := q.inside(window)
	if window.PixelX <= 0 || window.PixelY <= 0 {
		return q.whole(inside, args)
	}
	size := []any{window.PixelX, window.PixelY}
	large := q.whole(append(inside, "(b.xmax - b.xmin >= ? OR b.ymax - b.ymin >= ?)"), slices.Concat(args, size))
	cells := "SELECT min(b.id) AS one, count(*) AS n, avg((b.xmin + b.xmax) / 2) AS x, avg((b.ymin + b.ymax) / 2) AS y" +
		q.boxes() + where(append(inside, "b.xmax - b.xmin < ? AND b.ymax - b.ymin < ?")) +
		" GROUP BY floor(b.xmin / ?), floor(b.ymin / ?)"
	merged := "SELECT t." + schema.Quote(schema.ColumnID) + ", c.n, CASE WHEN c.n = 1 THEN t." + schema.Quote(q.field) +
		" END, c.x, c.y FROM (" + cells + ") AS c JOIN " + schema.Quote(q.table) + " AS t ON t." +
		schema.Quote(schema.ColumnRowID) + " = c.one"
	return Statement{SQL: merged + " UNION ALL " + large.SQL, Args: slices.Concat(q.where.args, args, size,
		[]any{schema.MergedPixels * window.PixelX, schema.MergedPixels * window.PixelY}, large.Args)}
}

// Extent reads the number of the objects and the box holding them all, NULL without any, from the
// index alone when there is no condition.
func (q *TileQuery) Extent() Statement {
	inside, args := q.inside(schema.Window{})
	return Statement{
		SQL:  "SELECT count(*), min(b.xmin), max(b.xmax), min(b.ymin), max(b.ymax)" + q.boxes() + where(inside),
		Args: slices.Concat(q.where.args, args),
	}
}

// whole reads the records one by one, with their geometry.
func (q *TileQuery) whole(inside []string, args []any) Statement {
	return Statement{
		SQL: "SELECT t." + schema.Quote(schema.ColumnID) + ", 1, +t." + schema.Quote(q.field) + ", 0, 0" + q.boxes() +
			" JOIN " + schema.Quote(q.table) + " AS t ON t." + schema.Quote(schema.ColumnRowID) + " = b.id" + where(inside),
		Args: slices.Concat(q.where.args, args),
	}
}

func (q *TileQuery) boxes() string {
	return " FROM " + schema.Quote(schema.BoxTable(q.table, q.field)) + " AS b"
}

// inside are the conditions on the boxes: the filters of the records, and the area.
func (q *TileQuery) inside(window schema.Window) ([]string, []any) {
	var conditions []string
	var args []any
	if q.where.sql != "" {
		// Asked of each box in the area, the records outside it being never read.
		conditions = append(conditions, "EXISTS (SELECT 1 FROM "+schema.Quote(q.table)+" WHERE "+
			schema.Quote(schema.ColumnRowID)+" = b.id AND ("+q.where.sql+"))")
	}
	if box := window.Area; box != nil {
		conditions = append(conditions, "b.xmax >= ? AND b.xmin <= ? AND b.ymax >= ? AND b.ymin <= ?")
		args = append(args, box.XMin, box.XMax, box.YMin, box.YMax)
	}
	return conditions, args
}

func where(conditions []string) string {
	if len(conditions) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(conditions, " AND ")
}
