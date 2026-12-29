package store

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// layers are the two sets of rules kept: the components', and the administrator's, which wins.
type layers struct {
	components, project *schema.Rules
}

func readLayers(ctx context.Context, db querier) (layers, error) {
	components, err := readLayer(ctx, db, metaComponentRules)
	if err != nil {
		return layers{}, err
	}
	project, err := readLayer(ctx, db, metaProjectRules)
	return layers{components: components, project: project}, err
}

func readLayer(ctx context.Context, db querier, key string) (*schema.Rules, error) {
	value, err := readMeta(ctx, db, key)
	if err != nil {
		return nil, err
	}
	rules, err := schema.DecodeRules([]byte(value))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", key, err)
	}
	return rules, nil
}

func writeLayer(ctx context.Context, conn *sql.Conn, key string, rules *schema.Rules) error {
	value, err := rules.Encode()
	if err != nil {
		return err
	}
	return writeMeta(ctx, conn, key, value)
}

func (l layers) write(ctx context.Context, conn *sql.Conn) error {
	if err := writeLayer(ctx, conn, metaComponentRules, l.components); err != nil {
		return err
	}
	return writeLayer(ctx, conn, metaProjectRules, l.project)
}

// apply forgets the tables gone, then adds the block to the layer of its owner, "" the administrator.
func (l layers) apply(component string, gone []string, block *schema.Block) {
	l.components.Drop(gone...)
	l.project.Drop(gone...)
	if component == "" {
		l.project.Apply(block)
	} else {
		l.components.Apply(block)
	}
}

// disappeared returns the tables dropped or renamed.
func disappeared(before, after []string) []string {
	var gone []string
	for _, name := range before {
		if !slices.ContainsFunc(after, func(other string) bool { return strings.EqualFold(other, name) }) {
			gone = append(gone, name)
		}
	}
	return gone
}

// resolved is a schema and what it was built from.
type resolved struct {
	schema  *schema.Schema
	columns map[string][]schema.Column
	rules   *schema.Rules
}

// resolveSchema builds the schema of the tables in place under the rules kept.
func resolveSchema(ctx context.Context, db querier) (*resolved, error) {
	kept, err := readLayers(ctx, db)
	if err != nil {
		return nil, err
	}
	rules := kept.components.Merged(kept.project)
	columns, err := describeColumns(ctx, db)
	if err != nil {
		return nil, err
	}
	current, err := schema.Resolve(rules, columns)
	if err != nil {
		return nil, err
	}
	if current.Versions, current.APIs, err = readVersions(ctx, db); err != nil {
		return nil, err
	}
	if current.LastVersion, current.Numbers, err = readNumbers(ctx, db); err != nil {
		return nil, err
	}
	return &resolved{schema: current, columns: columns, rules: rules}, nil
}
