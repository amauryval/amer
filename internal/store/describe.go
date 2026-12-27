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
	Writable  bool                        `json:"writable"`
	Tables    map[string]TableDescription `json:"tables"`
	Functions []string                    `json:"functions"` // those open to the public
}

// TableDescription is one table and the number of its records.
type TableDescription struct {
	schema.Definition
	Records int `json:"records"`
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
	described := Description{Version: current.version, Writable: s.writable(),
		Tables: map[string]TableDescription{}, Functions: []string{}}
	described.Functions = append(described.Functions,
		slices.Sorted(maps.Keys(current.schema.PublicFunctions))...)
	for name, existing := range current.existing {
		records, err := countOne(ctx, db, "SELECT count(*) FROM "+quote(name))
		if err != nil {
			return Description{}, err
		}
		described.Tables[name] = TableDescription{Definition: existing.Definition(), Records: records}
	}
	return described, nil
}
