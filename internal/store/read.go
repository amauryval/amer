package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const catalogWait = time.Millisecond

// read runs fn in a read transaction, with the catalog of the schema the transaction sees. A change
// committed before its catalog is in place is waited for, as long as ctx allows.
func (s *Store) read(ctx context.Context, fn func(context.Context, *sql.Tx, *catalog) error) error {
	for {
		if s.isClosing() {
			return ErrClosed
		}
		done, err := s.readAt(ctx, s.catalog.Load(), fn)
		if done || err != nil {
			if err != nil && s.isClosing() {
				return ErrClosed
			}
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the schema: %w", ctx.Err())
		case <-time.After(catalogWait):
		}
	}
}

// readAt runs fn unless the transaction sees another schema than the catalog's.
func (s *Store) readAt(ctx context.Context, current *catalog,
	fn func(context.Context, *sql.Tx, *catalog) error,
) (done bool, err error) {
	tx, err := s.readers.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin a read: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	version, err := readSchemaVersion(ctx, tx)
	if err != nil || version != current.version {
		return false, err
	}
	return true, fn(ctx, tx, current)
}
