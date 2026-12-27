package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
)

const lockFile = "amer.lock"

type fileLock struct {
	db   *sql.DB
	conn *sql.Conn
}

func acquireLock(ctx context.Context, dir string) (*fileLock, error) {
	db, err := openDB(filepath.Join(dir, lockFile), url.Values{busyParam: {"0"}})
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(ctx)
	if err == nil {
		if _, err = conn.ExecContext(ctx, "BEGIN EXCLUSIVE"); err == nil {
			return &fileLock{db: db, conn: conn}, nil
		}
		err = errors.Join(err, conn.Close())
	}
	busy := isBusy(err)
	err = errors.Join(err, db.Close())
	if busy {
		return nil, fmt.Errorf("%w: %w", ErrLocked, err)
	}
	return nil, fmt.Errorf("lock the work directory: %w", err)
}

func (l *fileLock) release() error {
	_, err := l.conn.ExecContext(context.Background(), "ROLLBACK")
	return errors.Join(err, l.conn.Close(), l.db.Close())
}
