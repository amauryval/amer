package datafile

import (
	"context"
	"database/sql"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Page is one page of the rows of a data file.
type Page struct {
	Items []map[string]any `json:"items"`
	Next  *string          `json:"next"`
}

// Rows reads one page of a file, with the filters, the sort and the pages of a list of records.
func (r *Reader) Rows(ctx context.Context, src Source, params url.Values) (_ Page, err error) {
	defer r.vanished(src, &err)
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return Page{}, err
	}
	fields := p.fields(p.typesInForce(src, nil))
	listing, problems := rules.ParseListing(fields, params)
	if problems != nil {
		return Page{}, &store.InvalidError{Problems: problems}
	}
	list := listOf(src, listing, fields)
	var offset int64
	if listing.Cursor != "" {
		var ok bool
		if offset, ok = rules.ReadPageCursor(listing.Cursor, list); !ok {
			return Page{}, &store.InvalidError{Problems: []schema.Problem{
				{Path: rules.ParamCursor, Code: schema.CodeUnknown}}}
		}
	}
	path, err := r.readable(ctx, src, p)
	if err != nil {
		return Page{}, err
	}
	items, err := r.items(ctx, p, fields, p.question(path, fields, listing, offset))
	page := Page{Items: items}
	if err != nil || len(page.Items) <= listing.Limit {
		return page, err
	}
	page.Items = page.Items[:listing.Limit]
	next, err := rules.PageCursor(list, offset+int64(listing.Limit))
	page.Next = &next
	return page, err
}

// Row reads the row of that rank, from 1, as a page gives it: ErrNotFound when there is none.
func (r *Reader) Row(ctx context.Context, src Source, rank int64) (_ map[string]any, err error) {
	defer r.vanished(src, &err)
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return nil, err
	}
	if rank < 1 || rank > p.rows {
		return nil, store.ErrNotFound
	}
	path, err := r.readable(ctx, src, p)
	if err != nil {
		return nil, err
	}
	fields := p.fields(p.typesInForce(src, nil))
	items, err := r.items(ctx, p, fields, p.question(path, fields, rules.Listing{}, rank-1))
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, store.ErrNotFound
	}
	return items[0], nil
}

// fields are the columns as those of a table, of the types in force.
func (p *profile) fields(types []schema.Type) []*schema.Field {
	fields := make([]*schema.Field, len(p.columns))
	for i, one := range p.columns {
		fields[i] = &schema.Field{Name: one.name, Type: types[i]}
	}
	return fields
}

// items asks a question of rows and gives each as an object of its columns.
func (r *Reader) items(ctx context.Context, p *profile, fields []*schema.Field, q question) ([]map[string]any, error) {
	items := []map[string]any{}
	err := r.read(ctx, r.engineOf(p), func(ctx context.Context, conn *sql.Conn) error {
		return scan(ctx, conn, len(fields), func(row []any) {
			item := make(map[string]any, len(fields))
			for i, field := range fields {
				item[field.Name] = served(row[i], field.Type)
			}
			items = append(items, item)
		}, q.query, q.args...)
	})
	return items, err
}

// listOf tells a list apart: its content, its filters, its sort and the types in force.
func listOf(src Source, listing rules.Listing, fields []*schema.Field) []string {
	list := []string{src.Digest}
	for _, field := range fields {
		list = append(list, field.Name, string(field.Type))
	}
	for _, condition := range listing.Conditions {
		list = append(list, condition.Canonical())
	}
	for _, order := range listing.Sort {
		direction := "+"
		if order.Descending {
			direction = "-"
		}
		list = append(list, direction+order.Field.Name)
	}
	return list
}
