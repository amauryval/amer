package store

import (
	"context"
	"database/sql"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// Description is the schema as the administration shows it.
type Description struct {
	Version   int                         `json:"version"`
	ReadOnly  string                      `json:"read_only"` // why it cannot change here, "" when it can
	Tables    map[string]TableDescription `json:"tables"`
	Functions []string                    `json:"functions"` // those open to the public
}

// TableDescription is one table, the number of its records and its component, "" for the project's.
type TableDescription struct {
	schema.Definition
	Records   int    `json:"records"`
	Component string `json:"component"`
}

// Describe returns the tables and their rules.
func (s *Store) Describe(ctx context.Context) (Description, error) {
	var described Description
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		var err error
		described, err = s.describe(ctx, tx, current)
		return err
	})
	return described, err
}

func (s *Store) describe(ctx context.Context, db querier, current *catalog) (Description, error) {
	described := Description{Version: current.version, ReadOnly: s.readOnly(),
		Tables: map[string]TableDescription{}, Functions: []string{}}
	described.Functions = append(described.Functions,
		slices.Sorted(maps.Keys(current.schema.PublicFunctions))...)
	instance := schema.Instance{Components: s.components()}
	for name, existing := range current.existing {
		records, err := countOne(ctx, db, "SELECT count(*) FROM "+quote(name))
		if err != nil {
			return Description{}, err
		}
		described.Tables[name] = TableDescription{Definition: existing.Definition(), Records: records,
			Component: instance.Component(name)}
	}
	return described, nil
}
