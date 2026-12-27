package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// disappeared returns the tables a migration dropped or renamed.
func disappeared(before, after []string) []string {
	var gone []string
	for _, name := range before {
		if !slices.ContainsFunc(after, func(other string) bool { return strings.EqualFold(other, name) }) {
			gone = append(gone, name)
		}
	}
	return gone
}

func droppedKey(m migration) string {
	return fmt.Sprintf("%s/%d", m.component, m.number)
}

// readDropped returns, by migration, the tables it dropped, which its files do not tell.
func readDropped(ctx context.Context, db querier) (map[string][]string, error) {
	value, err := readMeta(ctx, db, metaDropped)
	if err != nil {
		return nil, err
	}
	dropped := map[string][]string{}
	if err := json.Unmarshal([]byte(value), &dropped); err != nil {
		return nil, fmt.Errorf("read %s: %w", metaDropped, err)
	}
	return dropped, nil
}

func recordDropped(ctx context.Context, conn *sql.Conn, m migration, tables []string) error {
	if len(tables) == 0 {
		return nil
	}
	dropped, err := readDropped(ctx, conn)
	if err != nil {
		return err
	}
	dropped[droppedKey(m)] = tables
	value, err := json.Marshal(dropped)
	if err != nil {
		return fmt.Errorf("write %s: %w", metaDropped, err)
	}
	return writeMeta(ctx, conn, metaDropped, string(value))
}

// resolved is a schema and what it was built from.
type resolved struct {
	schema  *schema.Schema
	columns map[string][]schema.Column
	rules   *schema.Rules
}

// resolveSchema builds the schema from the blocks of the included migrations, nil including all.
func resolveSchema(ctx context.Context, db querier, all []migration, included map[migrationKey]bool) (
	*resolved, error,
) {
	dropped, err := readDropped(ctx, db)
	if err != nil {
		return nil, err
	}
	rules := schema.NewRules()
	for _, m := range all {
		if included == nil || included[m.key()] {
			rules.Drop(dropped[droppedKey(m)]...)
			rules.Apply(m.block)
		}
	}
	columns, err := describeColumns(ctx, db)
	if err != nil {
		return nil, err
	}
	current, err := schema.Resolve(rules, columns)
	return &resolved{schema: current, columns: columns, rules: rules}, err
}
