package rules

import (
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// maxTileText is the most characters of a text an object of a tile carries.
const maxTileText = "200"

// rowBits holds the number of any row.
const rowBits = "56"

// TileQuery reads what a tile holds of a geometry field, the filters and the search of a list applied.
type TileQuery struct {
	table, field string
	where        clause // empty without a condition
	SRID         int
	Shape        schema.Shape
	// Properties are the fields the objects carry, in the order asked.
	Properties []*schema.Field
	// Key is the same for two queries reading the same records and properties.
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
	a := split(params, &p, true, ParamFields, ParamSearch, ParamSearchIn)
	filters := v.filters(a.filters, &p)
	filters = append(filters, v.search(a.single[ParamSearch], a.single[ParamSearchIn], &p)...)
	properties := v.properties(a.single[ParamFields], schema.ColumnID, &p)
	if len(p) > 0 {
		return nil, sorted(p), true
	}
	q := &TileQuery{table: v.table, field: field.Name, SRID: field.SRID, Shape: field.Shape,
		Properties: properties}
	key := []string{v.fingerprint(filters, nil), field.Name}
	for _, property := range properties {
		key = append(key, property.Name)
	}
	q.Key = digestOf(key)
	if conditions := slices.Concat(v.where, filters); len(conditions) > 0 {
		q.where = every(conditions)
	}
	return q, nil, true
}

// properties reads the fields asked for the objects, own, which they always have, left aside.
func (v *View) properties(texts []string, own string, p *schema.Problems) []*schema.Field {
	if len(texts) == 0 || texts[0] == "" {
		return nil
	}
	var properties []*schema.Field
	for name := range strings.SplitSeq(texts[0], ",") {
		field := v.byName[name]
		switch {
		case field == nil || !carried(field.Type):
			p.Unknown(ParamFields)
		case name != own && !slices.Contains(properties, field):
			properties = append(properties, field)
		}
	}
	return properties
}

// carried reports whether an object of a tile can carry a value of the type.
func carried(t schema.Type) bool {
	switch t {
	case schema.Text, schema.Integer, schema.Decimal, schema.Boolean, schema.Date, schema.Instant, schema.Relation:
		return true
	default:
		return false
	}
}

// Statement reads the objects of the window, its rows being id, count, geometry or NULL, the box as
// xmin, ymin, xmax, ymax, and the properties. The objects smaller than a pixel are merged by cell,
// from their boxes alone.
func (q *TileQuery) Statement(window schema.Window) Statement {
	inside, args := q.inside(window)
	if window.PixelX <= 0 || window.PixelY <= 0 {
		return q.whole(inside, args)
	}
	size := []any{window.PixelX, window.PixelY}
	large := q.whole(append(inside, "(b.xmax - b.xmin >= ? OR b.ymax - b.ymin >= ?)"), slices.Concat(args, size))
	one, from, geometry := "min(b.id)", q.boxes(), "CASE WHEN c.n = 1 THEN t."+schema.Quote(q.field)+" END"
	if q.Shape == schema.CollectionShape {
		one, from = widest(q.field), from+" JOIN "+schema.Quote(q.table)+" AS w ON w."+
			schema.Quote(schema.ColumnRowID)+" = b.id"
		geometry = "+t." + schema.Quote(q.field)
	}
	cells := "SELECT " + one + " AS one, count(*) AS n, min(b.xmin) AS xmin, min(b.ymin) AS ymin, " +
		"max(b.xmax) AS xmax, max(b.ymax) AS ymax" + from +
		where(append(inside, "b.xmax - b.xmin < ? AND b.ymax - b.ymin < ?")) + " GROUP BY floor(b.xmin / ?), floor(b.ymin / ?)"
	merged := "SELECT t." + schema.Quote(schema.ColumnID) + ", c.n, " + geometry + ", c.xmin, c.ymin, c.xmax, c.ymax" +
		q.values("CASE WHEN c.n = 1 THEN ", " END") + " FROM (" + cells + ") AS c JOIN " +
		schema.Quote(q.table) + " AS t ON t." + schema.Quote(schema.ColumnRowID) + " = c.one"
	return Statement{SQL: merged + " UNION ALL " + large.SQL, Args: slices.Concat(q.where.args, args, size,
		[]any{schema.MergedPixels * window.PixelX, schema.MergedPixels * window.PixelY}, large.Args)}
}

// widest is the row of a cell of collections holding the widest kind, which is that of the cell: the
// kind is put above the bits of the row, then taken off.
func widest(field string) string {
	text := "w." + schema.Quote(field)
	return "max((CASE WHEN instr(" + text + `, 'Polygon"') THEN 2 WHEN instr(` + text +
		`, 'LineString"') THEN 1 ELSE 0 END << ` + rowBits + ") | b.id) & ((1 << " + rowBits + ") - 1)"
}

// values are the columns of the properties of a row of t, each between before and after. A text is
// cut, and an empty one is NULL.
func (q *TileQuery) values(before, after string) string {
	var columns strings.Builder
	for _, field := range q.Properties {
		// The unary plus keeps the driver from converting by declared type.
		value := "+t." + schema.Quote(field.Name)
		if field.Type != schema.Integer && field.Type != schema.Decimal && field.Type != schema.Boolean {
			value = "nullif(substr(t." + schema.Quote(field.Name) + ", 1, " + maxTileText + "), '')"
		}
		columns.WriteString(", " + before + value + after)
	}
	return columns.String()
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
		SQL: "SELECT t." + schema.Quote(schema.ColumnID) + ", 1, +t." + schema.Quote(q.field) + ", 0, 0, 0, 0" +
			q.values("", "") + q.boxes() + " JOIN " + schema.Quote(q.table) + " AS t ON t." +
			schema.Quote(schema.ColumnRowID) + " = b.id" + where(inside),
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
