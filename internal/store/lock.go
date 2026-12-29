package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

// LockName is the file of a work directory its lock is taken on.
const LockName = "amer.lock"

type fileLock struct {
	db   *sql.DB
	conn *sql.Conn
}

// LockDir locks a work directory, creating it, ErrLocked while another holds it.
func LockDir(ctx context.Context, dir string) (release func() error, err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create the work directory: %w", err)
	}
	lock, err := acquireLock(ctx, dir)
	if err != nil {
		return nil, err
	}
	return lock.release, nil
}

func acquireLock(ctx context.Context, dir string) (*fileLock, error) {
	db, err := openDB(filepath.Join(dir, LockName), url.Values{busyParam: {"0"}})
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
