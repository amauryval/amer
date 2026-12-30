package store

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"net/url"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// Included is the records the relations of an answer point at, by table then id.
type Included map[string]map[string]Record

// Page is one page of records; Next is nil on the last one.
type Page struct {
	Items    []Record `json:"items"`
	Next     *string  `json:"next"`
	Included Included `json:"included,omitzero"`
	// Projection is what is left to convert, nil when no other projection is asked.
	Projection *schema.Projection `json:"-"`
}

// Item is one record.
type Item struct {
	Item       Record             `json:"item"`
	Included   Included           `json:"included,omitzero"`
	Projection *schema.Projection `json:"-"`
}

// records is one read of the records of a table, in the transaction of its schema.
type records struct {
	db      querier
	schema  *schema.Schema
	version int // that of the schema
	view    *rules.View
	who     rules.Who
}

// List reads one page of a table, as who asks may read it.
func (s *Store) List(ctx context.Context, table string, who rules.Who, params url.Values) (Page, error) {
	var page Page
	err := s.readRecords(ctx, table, who, func(ctx context.Context, r records) error {
		var err error
		page, err = r.page(ctx, params)
		return err
	})
	return page, err
}

func (r records) page(ctx context.Context, params url.Values) (Page, error) {
	var page Page
	query, problems := r.view.List(params)
	if problems != nil {
		return page, &InvalidError{Problems: problems}
	}
	rows, err := r.rows(ctx, r.view, query.Statement)
	if err != nil {
		return page, err
	}
	rows, next, err := query.Page(rows)
	if err != nil {
		return page, fmt.Errorf("write the cursor: %w", err)
	}
	if next != "" {
		page.Next = &next
	}
	page.Projection = query.Projection
	page.Items = served(r.writing(r.view, query), rows)
	page.Included, err = r.included(ctx, query, page.Items)
	return page, err
}

// Find reads one record of a table, ErrNotFound when the caller may not read it.
func (s *Store) Find(ctx context.Context, table, id string, who rules.Who, params url.Values) (Item, error) {
	var item Item
	err := s.readRecords(ctx, table, who, func(ctx context.Context, r records) error {
		query, problems := r.view.One(id, params)
		if problems != nil {
			return &InvalidError{Problems: problems}
		}
		rows, err := r.rows(ctx, r.view, query.Statement)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrNotFound
		}
		item.Projection = query.Projection
		found := served(r.writing(r.view, query), rows[:1])
		item.Item = found[0]
		item.Included, err = r.included(ctx, query, found)
		return err
	})
	return item, err
}

func (s *Store) readRecords(ctx context.Context, table string, who rules.Who,
	fn func(context.Context, records) error,
) error {
	return s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		if err := current.bound(ctx); err != nil {
			return err
		}
		view, ok := rules.Read(current.schema, table, who)
		if !ok {
			return ErrNotFound
		}
		return fn(ctx, records{db: tx, schema: current.schema, version: current.version, view: view, who: who})
	})
}

func (r records) rows(ctx context.Context, view *rules.View, statement rules.Statement) ([][]any, error) {
	found, err := r.db.QueryContext(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return nil, fmt.Errorf("read the records: %w", err)
	}
	defer func() { _ = found.Close() }()
	var rows [][]any
	for found.Next() {
		row := make([]any, view.Width())
		targets := make([]any, len(row))
		for i := range row {
			targets[i] = &row[i]
		}
		if err := found.Scan(targets...); err != nil {
			return nil, fmt.Errorf("read a record: %w", err)
		}
		rows = append(rows, row)
	}
	return rows, found.Err()
}

// included reads, one query per table, the records pointed at that the caller may read.
func (r records) included(ctx context.Context, query *rules.Query, items []Record) (Included, error) {
	if len(query.Include) == 0 {
		return nil, nil
	}
	pointing := make([]map[string]any, len(items))
	for i, item := range items {
		pointing[i] = item
	}
	pointed := rules.Pointed(query.Include, pointing)
	included := Included{}
	for _, table := range slices.Sorted(maps.Keys(pointed)) {
		view, ok := rules.Target(r.schema, table, r.who)
		if !ok {
			continue
		}
		rows, err := r.rows(ctx, view, view.Among(pointed[table]))
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			continue
		}
		included[table] = make(map[string]Record, len(rows))
		for _, record := range served(r.writing(view, query), rows) {
			included[table][fmt.Sprint(record[columnID])] = record
		}
	}
	return included, nil
}

// writing is the view writing the geometries as the query asks.
func (r records) writing(view *rules.View, query *rules.Query) *rules.View {
	return view.WritingWKT(query.WKT).Projecting(query.Projection)
}

func served(view *rules.View, rows [][]any) []Record {
	items := make([]Record, len(rows))
	for i, row := range rows {
		items[i] = view.Record(row)
	}
	return items
}
