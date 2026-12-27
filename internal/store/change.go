package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// ErrSchemaReadOnly is a change of the schema without a directory to write it in.
var ErrSchemaReadOnly = errors.New("the schema is read only")

// SchemaChange is a change of the tables or of the public functions, made from a version of the
// schema.
type SchemaChange struct {
	schema.Change
	Version int
}

// SchemaPlan is what a change would do: the migration it writes, the values it loses and the
// records that forbid it.
type SchemaPlan struct {
	SQL      string           `json:"sql"`
	Lost     map[string]int   `json:"lost"`
	Problems []schema.Problem `json:"problems"`

	title string
}

// SchemaConflictError is a change made from a version of the schema that is no longer in place.
type SchemaConflictError struct {
	Current int
}

func (e *SchemaConflictError) Error() string {
	return fmt.Sprintf("version conflict: the schema is at version %d", e.Current)
}

// InUseError is a table a hook names, which cannot be dropped.
type InUseError struct {
	Table string
}

func (e *InUseError) Error() string {
	return fmt.Sprintf("table %q is named by a hook", e.Table)
}

// Plan describes a change without making it.
func (s *Store) Plan(ctx context.Context, change SchemaChange) (SchemaPlan, error) {
	var planned SchemaPlan
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		var err error
		planned, err = s.plan(ctx, tx, current, change)
		return err
	})
	return planned, err
}

// Change writes a change as the project's next migration, applies it and returns the new version of
// the schema. It must not be called from within a write.
func (s *Store) Change(ctx context.Context, change SchemaChange) (int, error) {
	var version int
	var failure error
	err := s.onWriter(ctx, func(ctx context.Context) {
		version, failure = s.changeSchema(ctx, change)
	})
	return version, errors.Join(err, failure)
}

// changeSchema plans again on the writer, between two groups, where nothing moves under it.
func (s *Store) changeSchema(ctx context.Context, change SchemaChange) (int, error) {
	planned, err := s.plan(ctx, s.writer, s.catalog.Load(), change)
	if err != nil {
		return 0, err
	}
	if !s.writable() {
		return 0, ErrSchemaReadOnly
	}
	directory, err := s.inStep(ctx)
	if err != nil {
		return 0, err
	}
	if len(planned.Problems) > 0 {
		return 0, &InvalidError{Problems: planned.Problems}
	}
	if planned.SQL == "" {
		return change.Version, nil
	}
	return s.applyChange(ctx, directory, planned)
}

func (s *Store) plan(ctx context.Context, db querier, current *catalog, change SchemaChange) (SchemaPlan, error) {
	planned := SchemaPlan{Lost: map[string]int{}, Problems: []schema.Problem{}}
	if change.Version != current.version {
		return planned, &SchemaConflictError{Current: current.version}
	}
	drop := change.Drop && change.Function == ""
	if drop && current.tables[change.Table] == nil {
		return planned, fmt.Errorf("%w: %q", ErrUnknownTable, change.Table)
	}
	instance := schema.Instance{Tables: current.existing, PublicFunctions: current.schema.PublicFunctions,
		Components: s.components()}
	migration, problems, err := schema.Generate(instance, change.Change)
	if err != nil {
		return planned, err
	}
	if len(problems) > 0 {
		return planned, &InvalidError{Problems: problems}
	}
	if drop {
		if err := s.droppable(current, change.Table); err != nil {
			return planned, err
		}
	}
	planned.SQL, planned.title = migration.Text, migration.Title
	return planned, count(ctx, db, migration, &planned)
}

func (s *Store) components() []string {
	var components []string
	for _, series := range s.series {
		if series.Component != "" {
			components = append(components, series.Component)
		}
	}
	return components
}

func (s *Store) droppable(current *catalog, name string) error {
	if len(s.hooks[name]) > 0 {
		return &InUseError{Table: name}
	}
	for _, other := range slices.Sorted(maps.Keys(current.existing)) {
		if other == name {
			continue
		}
		for _, field := range current.existing[other].Table.Fields {
			if strings.EqualFold(field.Target, name) {
				return &ReferencedError{Table: other, Field: field.Name}
			}
		}
		for _, column := range current.existing[other].Columns {
			if strings.EqualFold(column.References, name) {
				return &ReferencedError{Table: other, Field: column.Name}
			}
		}
	}
	return nil
}
