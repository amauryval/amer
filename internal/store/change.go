package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// SchemaChange is a change of the tables, of who may call the functions or of a version of the API,
// made from a version of the schema.
type SchemaChange struct {
	schema.Change
	Version int
	// Copy says the change makes the table a copy fills, or removes it.
	Copy bool
}

// SchemaPlan is what a change would do: whether it changes anything, the values it loses and the
// records that forbid it.
type SchemaPlan struct {
	Changes  bool             `json:"changes"`
	Lost     map[string]int   `json:"lost"`
	Problems []schema.Problem `json:"problems"`
}

// SchemaConflictError is a change made from a version of the schema that is no longer in place.
type SchemaConflictError struct {
	Current int
}

func (e *SchemaConflictError) Error() string {
	return fmt.Sprintf("version conflict: the schema is at version %d", e.Current)
}

// InUseError is a table a hook names, which can be neither dropped nor renamed, one a
// component's table references, which cannot be renamed, or one a copy is filling, whose
// structure cannot change.
type InUseError struct {
	Table string
}

func (e *InUseError) Error() string {
	return fmt.Sprintf("table %q is in use by a hook or a component", e.Table)
}

// loses reports whether a record would lose a value.
func (p SchemaPlan) loses() bool {
	for _, n := range p.Lost {
		if n > 0 {
			return true
		}
	}
	return false
}

// Plan describes a change without making it.
func (s *Store) Plan(ctx context.Context, change SchemaChange) (SchemaPlan, error) {
	var planned SchemaPlan
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		var err error
		planned, _, err = s.plan(ctx, tx, current, change)
		return err
	})
	return planned, err
}

// Change applies a change to the database and returns the new version of the schema. It must not be
// called from within a write.
func (s *Store) Change(ctx context.Context, change SchemaChange) (int, error) {
	version, _, err := s.change(ctx, change)
	return version, err
}

// change also returns what the change did, nil when it is refused.
func (s *Store) change(ctx context.Context, change SchemaChange) (int, *schema.Effect, error) {
	var version int
	var effect *schema.Effect
	var touched []string
	var failure error
	err := s.onWriter(ctx, func(ctx context.Context) {
		version, effect, touched, failure = s.changeSchema(ctx, change)
	})
	if s.listener != nil && touched != nil {
		s.listener.Changed(touched)
	}
	return version, effect, errors.Join(err, failure)
}

// changeSchema plans again on the writer, between two groups, where nothing moves under it. It
// returns its effect and the tables touched by the change it applied.
func (s *Store) changeSchema(ctx context.Context, change SchemaChange) (int, *schema.Effect, []string, error) {
	planned, effect, err := s.plan(ctx, s.writer, s.catalog.Load(), change)
	if err != nil {
		return 0, nil, nil, err
	}
	if len(planned.Problems) > 0 {
		return 0, nil, nil, &InvalidError{Problems: planned.Problems}
	}
	if effect.Empty() {
		return change.Version, effect, nil, nil
	}
	if err := checkFingerprint(ctx, s.writer); err != nil {
		return 0, nil, nil, err
	}
	version, err := s.applyChange(ctx, change, effect, planned.loses())
	if err != nil {
		return 0, nil, nil, err
	}
	if rename := effect.APIRename; rename != nil {
		s.uses.rename(*rename)
	}
	return version, effect, touchedTables(change, effect), nil
}

// touchedTables names the table changed or dropped, and the former name of one renamed. A change of
// a version of the API touches no table: it is an empty list, not nil. What the main API allows touches
// the tables it is said of.
func touchedTables(change SchemaChange, effect *schema.Effect) []string {
	switch {
	case change.API != nil && change.API.Allows != nil:
		return slices.Sorted(maps.Keys(change.API.Allows))
	case change.API != nil:
		return []string{}
	case change.Function != "":
		return nil
	}
	tables := []string{change.Table}
	if effect.Rename != nil {
		tables = append(tables, effect.Rename.From, effect.Rename.To)
	}
	slices.Sort(tables)
	return slices.Compact(tables)
}

func (s *Store) plan(ctx context.Context, db querier, current *catalog, change SchemaChange) (
	SchemaPlan, *schema.Effect, error,
) {
	planned := SchemaPlan{Lost: map[string]int{}, Problems: []schema.Problem{}}
	if change.Version != current.version {
		return planned, nil, &SchemaConflictError{Current: current.version}
	}
	drop := change.Drop && change.Function == ""
	if drop && current.tables[change.Table] == nil {
		return planned, nil, fmt.Errorf("%w: %q", ErrNoTable, change.Table)
	}
	if change.API != nil && !knownTarget(current.schema, *change.API) {
		return planned, nil, ErrNotFound
	}
	effect, problems, err := schema.Generate(s.instance(current), change.Change)
	if err != nil {
		return planned, nil, err
	}
	if len(problems) > 0 {
		return planned, nil, &InvalidError{Problems: problems}
	}
	if drop {
		if err := s.droppable(current, change.Table); err != nil {
			return planned, nil, err
		}
	}
	if effect.Rename != nil {
		if err := s.renamable(current, effect.Rename.From); err != nil {
			return planned, nil, err
		}
	}
	if err := refuseCopied(ctx, db, change, effect); err != nil {
		return planned, nil, err
	}
	planned.Changes = !effect.Empty()
	return planned, effect, count(ctx, db, effect, &planned)
}

// instance is what a change of the catalog given is made from.
func (s *Store) instance(current *catalog) schema.Instance {
	return schema.Instance{Tables: current.existing, Functions: current.schema.Functions,
		Components: s.components(), AdminRole: s.adminRole,
		Versions: current.schema.Versions, LastVersion: current.schema.LastVersion,
		APIs: current.schema.APIs, Numbers: current.schema.Numbers, Now: time.Now()}
}

// knownTarget reports that what a change of the versions is made on is there: the API, and the
// frozen version it names. The current one of the main API is neither replaced nor dropped.
func knownTarget(current *schema.Schema, change schema.VersionChange) bool {
	if change.Create {
		return true
	}
	history, known := current.History(change.API)
	switch {
	case change.Rename != nil:
		return change.API != "" && known
	case change.Allows != nil:
		return change.API == ""
	case !known:
		return false
	case change.Name != "":
		_, standing := current.Named(change.API, change.Name)
		return standing == schema.FrozenVersion && change.Name != history.CurrentName()
	default:
		return change.API != "" || !change.Drop && change.Put == nil
	}
}

func (s *Store) components() []string {
	var components []string
	for _, series := range s.series {
		components = append(components, series.Component)
	}
	return components
}

func (s *Store) droppable(current *catalog, name string) error {
	if len(s.hooks[name]) > 0 {
		return &InUseError{Table: name}
	}
	for _, other := range slices.Sorted(maps.Keys(current.existing)) {
		if field := referringField(current.existing[other], name); other != name && field != "" {
			return &ReferencedError{Table: other, Field: field}
		}
	}
	return nil
}

// referringField names a field or a column of a table that references another, "" when none does.
func referringField(from schema.Existing, name string) string {
	for _, field := range from.Table.Fields {
		if strings.EqualFold(field.Target, name) {
			return field.Name
		}
	}
	for _, column := range from.Columns {
		if strings.EqualFold(column.References, name) {
			return column.Name
		}
	}
	return ""
}
