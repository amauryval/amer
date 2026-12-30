package rules

import (
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// Statement is a query of SQL and its arguments; its rows hold the columns of a view.
type Statement struct {
	SQL  string
	Args []any
}

// Query is one read of records as asked.
type Query struct {
	Statement
	Include     []*schema.Field    // the relations whose records are asked too, nil when none
	WKT         bool               // whether the geometries are written as WKT
	Projection  *schema.Projection // nil unless another projection is asked
	view        *View
	keys        []key
	fingerprint string
	limit       int
}

// List turns a request into the read of one page, or returns all that is wrong with it.
func (v *View) List(params url.Values) (*Query, []schema.Problem) {
	var p schema.Problems
	a := split(params, &p, true, ParamAs, ParamCursor, ParamGeometry, ParamInclude, ParamLimit,
		ParamSearch, ParamSearchIn, ParamSort,
		ParamSRID)
	found := len(p)
	filters, keys := v.filters(a.filters, &p), v.order(a.single[ParamSort], &p)
	filters = append(filters, v.search(a.single[ParamSearch], a.single[ParamSearchIn], &p)...)
	sameList := len(p) == found
	q := &Query{view: v, keys: keys, fingerprint: v.fingerprint(filters, keys),
		Include: v.included(a.single[ParamInclude], &p), WKT: asWKT(a.single[ParamGeometry], &p),
		Projection: asSRID(a.single[ParamSRID], &p)}
	most := int64(MaxLimit)
	if v.boxed(a.filters) {
		most = MaxBoxLimit
	}
	q.limit = limit(a.single[ParamLimit], most, &p)
	conditions := slices.Concat(v.where, filters)
	if texts := a.single[ParamCursor]; len(texts) > 0 {
		c, ok := decodeCursor(texts[0])
		switch {
		case !ok || sameList && (c.List != q.fingerprint || len(c.Values) != len(keys)):
			p.Unknown(ParamCursor)
		case sameList:
			conditions = append(conditions, after(keys, c.Values))
		}
	}
	if len(p) > 0 {
		return nil, sorted(p)
	}
	q.Statement = v.statement(conditions, orderBy(keys)+" LIMIT ?", q.limit+1)
	return q, nil
}

// One turns a request into the read of one record, or returns all that is wrong with it.
func (v *View) One(id string, params url.Values) (*Query, []schema.Problem) {
	var p schema.Problems
	a := split(params, &p, false, ParamAs, ParamGeometry, ParamInclude, ParamSRID)
	q := &Query{view: v, Include: v.included(a.single[ParamInclude], &p),
		WKT: asWKT(a.single[ParamGeometry], &p), Projection: asSRID(a.single[ParamSRID], &p)}
	if len(p) > 0 {
		return nil, sorted(p)
	}
	byID := clause{sql: schema.Quote(schema.ColumnID) + " = ?", args: []any{id}}
	q.Statement = v.statement(append(slices.Clone(v.where), byID), "")
	return q, nil
}

// Among reads the records of those ids the view opens.
func (v *View) Among(ids []string) Statement {
	listed := make([]any, len(ids))
	for i, id := range ids {
		listed[i] = id
	}
	byID := among("", v.byName[schema.ColumnID], listed)
	return v.statement(slices.Concat(v.where, byID), "")
}

// Opens finds the record of that id, when the view opens it.
func (v *View) Opens(id string) Statement {
	where := every(append(slices.Clone(v.where), clause{sql: schema.Quote(schema.ColumnID) + " = ?", args: []any{id}}))
	return Statement{SQL: "SELECT 1 FROM " + schema.Quote(v.table) + " WHERE " + where.sql, Args: where.args}
}

func (v *View) statement(conditions []clause, tail string, args ...any) Statement {
	columns := make([]string, len(v.fields))
	for i, field := range v.fields {
		columns[i] = v.column(field)
	}
	where := every(conditions)
	return Statement{
		SQL: "SELECT " + strings.Join(columns, ", ") + " FROM " + schema.Quote(v.table) +
			" WHERE " + where.sql + tail,
		Args: slices.Concat(where.args, args),
	}
}

func (v *View) column(field *schema.Field) string {
	table := schema.Quote(v.table)
	if !field.Type.IsList() {
		// The unary plus keeps the driver from converting by declared type.
		return "+" + table + "." + schema.Quote(field.Name)
	}
	// The alias starts with _, which no table of a project does.
	return "(SELECT json_group_array(_link.target ORDER BY _link.position) FROM " +
		schema.Quote(schema.LinkTable(v.table, field.Name)) + " AS _link WHERE _link.record = " +
		table + "." + schema.Quote(schema.ColumnID) + ")"
}

// Width is the number of columns of a row.
func (v *View) Width() int {
	return len(v.fields)
}

// Record turns a row into the record the caller receives.
func (v *View) Record(row []any) map[string]any {
	record := make(map[string]any, len(v.fields))
	for i, field := range v.fields {
		record[field.Name] = v.value(field, row[i])
	}
	return record
}

func (v *View) value(field *schema.Field, stored any) any {
	switch {
	case field.Type != schema.Geometry:
		return field.Serve(stored)
	case v.to != nil && v.to.SRID != field.SRID:
		return v.to.Add(stored, field.SRID, v.wkt)
	case v.wkt:
		return schema.WKT(stored)
	default:
		return field.Serve(stored)
	}
}

// Page keeps the rows of a page out of those read, and the cursor of the next, "" on the last.
func (q *Query) Page(rows [][]any) ([][]any, string, error) {
	if len(rows) <= q.limit {
		return rows, "", nil
	}
	rows = rows[:q.limit]
	last := rows[len(rows)-1]
	c := cursor{List: q.fingerprint, Values: make([]any, len(q.keys))}
	for i, k := range q.keys {
		c.Values[i] = last[slices.Index(q.view.fields, k.field)]
	}
	next, err := encodeCursor(c)
	return rows, next, err
}
