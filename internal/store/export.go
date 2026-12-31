package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
)

// Export is one reading of a whole table, under one state of the database.
type Export struct {
	Query *rules.ExportQuery
	Count func(context.Context) (int64, error)
	// Each gives to visit the columns of every record, in a slice it reuses.
	Each func(ctx context.Context, columns []rules.ExportColumn, visit func([]any) error) error
}

// Export runs fn in one read transaction, held until it returns, as who asks may read the table.
func (s *Store) Export(ctx context.Context, table string, who rules.Who, params url.Values,
	fn func(context.Context, Export) error,
) error {
	return s.readRecords(ctx, table, who, func(ctx context.Context, r records) error {
		query, problems := r.view.Export(params)
		if problems != nil {
			return &InvalidError{Problems: problems}
		}
		return fn(ctx, Export{Query: query,
			Count: func(ctx context.Context) (int64, error) {
				stmt := query.Count()
				var n int64
				err := r.db.QueryRowContext(ctx, stmt.SQL, stmt.Args...).Scan(&n)
				return n, err
			},
			Each: func(ctx context.Context, columns []rules.ExportColumn, visit func([]any) error) error {
				return eachRow(ctx, r.db, query.Statement(columns), len(columns), visit)
			}})
	})
}

func eachRow(ctx context.Context, db querier, statement rules.Statement, width int,
	visit func([]any) error,
) (err error) {
	rows, err := db.QueryContext(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return fmt.Errorf("read the records: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	row := make([]any, width)
	targets := make([]any, width)
	for i := range row {
		targets[i] = &row[i]
	}
	for rows.Next() {
		if err := rows.Scan(targets...); err != nil {
			return fmt.Errorf("read a record: %w", err)
		}
		if err := visit(row); err != nil {
			return err
		}
	}
	return rows.Err()
}
