package store

import (
	"context"
	"database/sql"
	"fmt"
)

// Query runs a query on the read-only pool; the caller closes the rows.
func (s *Store) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if s.isClosing() {
		return nil, ErrClosed
	}
	rows, err := s.readers.QueryContext(ctx, query, args...)
	if err != nil {
		if s.isClosing() {
			return nil, ErrClosed
		}
		return nil, fmt.Errorf("query: %w", err)
	}
	return rows, nil
}
