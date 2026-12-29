package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/amauryval/amer/internal/schema"
)

// ReadSchema reads the schema of a work directory, taking no lock and writing nothing to its
// database, whether or not an instance runs on it.
func ReadSchema(ctx context.Context, dir string) (read *schema.Schema, err error) {
	path := filepath.Join(dir, DatabaseFile)
	// SQLite would not tell a missing database from an unreadable one.
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("no database to read in %q: %w", dir, err)
	}
	db, err := openReaders(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin a read: %w", err)
	}
	defer func() { err = errors.Join(err, tx.Rollback()) }()
	current, err := resolveSchema(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("read the schema of %q: %w", dir, err)
	}
	return current.schema, nil
}
