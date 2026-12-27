package store

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// count asks the database what a change loses and which records forbid it.
func count(ctx context.Context, db querier, effect *schema.Effect, planned *SchemaPlan) error {
	for key, query := range effect.Lost {
		n, err := countOne(ctx, db, query)
		if err != nil {
			return err
		}
		planned.Lost[key] = n
	}
	for _, check := range effect.Checks {
		if check.Probe != nil {
			if err := probe(ctx, db, check, planned); err != nil {
				return err
			}
			continue
		}
		n, err := countOne(ctx, db, check.Query)
		if err != nil {
			return err
		}
		if n > 0 {
			planned.Problems = append(planned.Problems,
				schema.Problem{Path: check.Path, Code: check.Code, Params: map[string]any{"records": n}})
		}
	}
	return nil
}

func countOne(ctx context.Context, db querier, query string) (int, error) {
	var n int
	if err := db.QueryRowContext(ctx, query).Scan(&n); err != nil {
		return 0, fmt.Errorf("count the records: %w", err)
	}
	return n, nil
}

// probe counts, by constraint, the values breaking it.
func probe(ctx context.Context, db querier, check schema.Check, planned *SchemaPlan) error {
	rows, err := db.QueryContext(ctx, check.Query)
	if err != nil {
		return fmt.Errorf("check the values: %w", err)
	}
	defer func() { _ = rows.Close() }()
	broken := map[string]*schema.Problem{}
	counts := map[string]int{}
	for rows.Next() {
		var value any
		if err := rows.Scan(&value); err != nil {
			return fmt.Errorf("check a value: %w", err)
		}
		if _, problem := check.Probe.Check(value); problem != nil {
			broken[problem.Code] = problem
			counts[problem.Code]++
		}
	}
	for _, code := range slices.Sorted(maps.Keys(broken)) {
		params := maps.Clone(broken[code].Params)
		if params == nil {
			params = map[string]any{}
		}
		params["records"] = counts[code]
		planned.Problems = append(planned.Problems, schema.Problem{Path: check.Path, Code: code, Params: params})
	}
	return rows.Err()
}
