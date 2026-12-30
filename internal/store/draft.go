package store

import (
	"context"
	"database/sql"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// Draft is a table a change would create, records being checked against it without being written.
type Draft struct {
	table table
}

// Draft checks the creation of a table as Change would, and gives what checks its records.
func (s *Store) Draft(ctx context.Context, change SchemaChange) (*Draft, error) {
	var draft *Draft
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		if change.Version != current.version {
			return &SchemaConflictError{Current: current.version}
		}
		for name := range current.existing {
			if strings.EqualFold(name, change.Table) {
				return &InvalidError{Problems: []schema.Problem{{Path: "name", Code: schema.CodeUnique}}}
			}
		}
		if _, _, err := s.plan(ctx, tx, current, change); err != nil {
			return err
		}
		def, problems, err := schema.NewTable(s.instance(current), change.Table, change.Put)
		if len(problems) > 0 {
			return &InvalidError{Problems: problems}
		}
		draft = &Draft{table: table{name: change.Table, def: def}}
		return err
	})
	return draft, err
}

// Check gives what a create would store of the values, and what would refuse it but for what the
// records already there say.
func (d *Draft) Check(values Record) (Record, []schema.Problem) {
	record, w := d.table.input(values)
	d.table.checkNew(record, w)
	return w.columns, w.problems
}
