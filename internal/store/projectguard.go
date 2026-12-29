package store

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// describeState reads the schema and the tables as they are in the transaction under way.
func (s *Store) describeState(ctx context.Context) (*catalog, error) {
	current, err := resolveSchema(ctx, s.writer)
	if err != nil {
		return nil, err
	}
	existing, err := describeExisting(ctx, s.writer, current)
	if err != nil {
		return nil, err
	}
	return &catalog{schema: current.schema, existing: existing}, nil
}

// guardStep refuses of what a step did what a change of the administrator is refused.
func (s *Store) guardStep(ctx context.Context, before, after *catalog, rename *schema.TableRename) error {
	for _, hook := range s.declaredHooks {
		if before.schema.Tables[hook.Table] != nil && after.schema.Tables[hook.Table] == nil {
			return &InUseError{Table: hook.Table}
		}
	}
	if err := s.guardComponents(before, after); err != nil {
		return err
	}
	if err := schema.CheckServed(before.schema, after.schema, rename); err != nil {
		return err
	}
	return s.checkTightened(ctx, before, after, rename)
}

func (s *Store) guardComponents(before, after *catalog) error {
	tables := slices.Concat(slices.Collect(maps.Keys(before.existing)), slices.Collect(maps.Keys(after.existing)))
	for _, name := range slices.Sorted(slices.Values(tables)) {
		if s.componentOf(name) == "" {
			continue
		}
		was, err := written(componentContent(before.existing[name]))
		if err != nil {
			return err
		}
		is, err := written(componentContent(after.existing[name]))
		if err != nil {
			return err
		}
		if was != is {
			return &schema.ComponentTableError{Table: name}
		}
	}
	return nil
}

// componentContent is what only the component changes of its table, not what is served of it.
func componentContent(existing schema.Existing) tableContent {
	if existing.Table == nil {
		return tableContent{}
	}
	content := contentOf(existing)
	definition := &content.Definition
	definition.API, definition.Public, definition.Roles, definition.Realtime = false, nil, nil, false
	return content
}

// checkTightened refuses the records breaking what a step tightened.
func (s *Store) checkTightened(ctx context.Context, before, after *catalog, rename *schema.TableRename) error {
	for _, name := range slices.Sorted(maps.Keys(after.existing)) {
		if s.componentOf(name) != "" {
			continue
		}
		former := name
		if rename != nil && name == rename.To {
			former = rename.From
		}
		var found SchemaPlan
		checks := schema.Tightened(before.existing[former], after.existing[name])
		if err := count(ctx, s.writer, &schema.Effect{Checks: checks}, &found); err != nil {
			return err
		}
		if len(found.Problems) > 0 {
			broken := found.Problems[0]
			return breaking(broken.Params["records"], broken.Code, name, strings.TrimPrefix(broken.Path, "fields."))
		}
	}
	return nil
}

func breaking(records any, constraint, table, fields string) error {
	return fmt.Errorf("%v records break %q of %s.%s", records, constraint, table, fields)
}
