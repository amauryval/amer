package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

func fingerprintOf(parts []string) string {
	hash := sha256.New()
	for _, part := range parts {
		_, _ = hash.Write([]byte(part))
		_, _ = hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func schemaFingerprint(ctx context.Context, db querier) (string, error) {
	statements, err := readStrings(ctx, db, `SELECT sql FROM sqlite_schema
		WHERE sql IS NOT NULL AND substr(name, 1, 1) <> '_' AND lower(substr(name, 1, 7)) <> 'sqlite_'
		ORDER BY sql`)
	if err != nil {
		return "", fmt.Errorf("read the schema: %w", err)
	}
	return fingerprintOf(statements), nil
}

func checkFingerprint(ctx context.Context, db querier) error {
	recorded, err := readMeta(ctx, db, metaFingerprint)
	if err != nil {
		return err
	}
	actual, err := schemaFingerprint(ctx, db)
	if err != nil {
		return err
	}
	if actual != recorded {
		return errors.New("the tables were changed by another tool since the last migration")
	}
	return nil
}

func readStrings(ctx context.Context, db querier, query string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}
