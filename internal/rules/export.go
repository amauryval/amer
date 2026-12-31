package rules

import (
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// ExportColumn is a field of an export, under the name it is served by.
type ExportColumn struct {
	Name  string
	Field *schema.Field
}

// ExportQuery reads every record of a list, its filters, search and sort applied.
type ExportQuery struct {
	// Columns are the fields asked, or else all those the view shows but the version of the record.
	Columns []ExportColumn
	// Geometries are all the geometry fields the view shows, asked or not.
	Geometries []ExportColumn
	// SRID is the projection asked, 0 for none.
	SRID int

	view       *View
	conditions []clause
	order      string
}

// Export turns a request into the read of a whole table, or returns all that is wrong with it.
func (v *View) Export(params url.Values) (*ExportQuery, []schema.Problem) {
	var p schema.Problems
	a := split(params, &p, true, ParamAs, ParamFields, ParamSearch, ParamSearchIn, ParamSort, ParamSRID)
	filters, keys := v.filters(a.filters, &p), v.order(a.single[ParamSort], &p)
	filters = append(filters, v.search(a.single[ParamSearch], a.single[ParamSearchIn], &p)...)
	q := &ExportQuery{view: v, Columns: v.exported(a.single[ParamFields], &p),
		conditions: slices.Concat(v.where, filters)}
	if projection := asSRID(a.single[ParamSRID], &p); projection != nil {
		q.SRID = projection.SRID
	}
	if len(p) > 0 {
		return nil, sorted(p)
	}
	q.order = orderBy(keys)
	for _, field := range v.fields {
		if field.Type == schema.Geometry {
			q.Geometries = append(q.Geometries, ExportColumn{Name: field.Name, Field: field})
		}
	}
	return q, nil
}

// exported reads the fields asked, each once, all of them without any.
func (v *View) exported(texts []string, p *schema.Problems) []ExportColumn {
	var columns []ExportColumn
	if len(texts) == 0 || texts[0] == "" {
		for _, field := range v.fields {
			if field.Name != schema.ColumnVersion {
				columns = append(columns, ExportColumn{Name: field.Name, Field: field})
			}
		}
		return columns
	}
	for name := range strings.SplitSeq(texts[0], ",") {
		field := v.byName[name]
		switch {
		case field == nil:
			p.Unknown(ParamFields)
		case !slices.ContainsFunc(columns, func(c ExportColumn) bool { return c.Field == field }):
			columns = append(columns, ExportColumn{Name: name, Field: field})
		}
	}
	return columns
}

// Count uses the same visibility and filters as the export, without sorting or reading fields.
func (q *ExportQuery) Count() Statement {
	where := every(q.conditions)
	return Statement{SQL: "SELECT count(*) FROM " + schema.Quote(q.view.table) + " WHERE " + where.sql, Args: where.args}
}

// Statement reads the records, their rows holding the columns given.
func (q *ExportQuery) Statement(columns []ExportColumn) Statement {
	narrowed := *q.view
	narrowed.fields = make([]*schema.Field, len(columns))
	for i, column := range columns {
		narrowed.fields[i] = column.Field
	}
	return narrowed.statement(q.conditions, q.order)
}
