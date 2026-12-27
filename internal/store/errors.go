package store

import (
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// The failures a caller may tell apart.
var (
	ErrNotFound      = errors.New("record not found")
	ErrClosed        = errors.New("store closed")
	ErrLocked        = errors.New("work directory locked by another process")
	ErrConstraint    = errors.New("constraint failed")
	ErrUnknownColumn = errors.New("unknown column")
	ErrUnknownTable  = errors.New("unknown table")
)

var errTxDone = errors.New("transaction already ended")

// ConflictError is a write made from a version of a record that is no longer the current one.
type ConflictError struct {
	Current Record
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("version conflict: the current version is %v", e.Current[columnVersion])
}

// Refusal is what a hook returns to refuse a write.
type Refusal struct {
	Code   string
	Params map[string]any
}

func (r *Refusal) Error() string {
	return "write refused: " + r.Code
}

func primaryCode(err error) int {
	var failure *sqlite.Error
	if !errors.As(err, &failure) {
		return sqlite3.SQLITE_OK
	}
	return failure.Code() & 0xff
}

func isBusy(err error) bool {
	return primaryCode(err) == sqlite3.SQLITE_BUSY
}

func statementError(action string, err error) error {
	if primaryCode(err) == sqlite3.SQLITE_CONSTRAINT {
		return fmt.Errorf("%s: %w: %w", action, ErrConstraint, err)
	}
	return fmt.Errorf("%s: %w", action, err)
}
