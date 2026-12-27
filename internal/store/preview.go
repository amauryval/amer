package store

import (
	"context"
	"database/sql"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// Preview reads the first page a visitor would receive of a table, were it switched on under public.
func (s *Store) Preview(ctx context.Context, table string, public *schema.PublicDefinition) (Page, error) {
	var page Page
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		if current.schema.Tables[table] == nil {
			return ErrNotFound
		}
		previewed, problems := current.schema.Previewed(table, public)
		if len(problems) > 0 {
			return &InvalidError{Problems: problems}
		}
		view, _ := rules.Read(previewed, table, rules.Who{})
		var err error
		page, err = records{db: tx, schema: previewed, view: view}.page(ctx, nil)
		return err
	})
	return page, err
}
