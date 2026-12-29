package store

import (
	"errors"
	"fmt"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/amauryval/amer/internal/schema"
)

// The failures a caller may tell apart.
var (
	ErrNotFound     = errors.New("record not found")
	ErrForbidden    = errors.New("no right to write the table")
	ErrClosed       = errors.New("store closed")
	ErrLocked       = errors.New("work directory locked by another process")
	ErrConstraint   = errors.New("constraint failed")
	ErrUnknownTable = errors.New("unknown table")
	ErrNotWritable  = errors.New("the migrations are not written here")
)

// ErrNoTable is a write or a drop asked of the API on a table that does not exist.
var ErrNoTable = fmt.Errorf("%w: no such table", ErrNotFound)

var errTxDone = errors.New("transaction already ended")

// ConflictError is a write made from a version of a record that is no longer the current one.
type ConflictError struct {
	Current Record
	table   string
}

// Table is the table of the current record when it may be another than the one written, "" otherwise.
func (e *ConflictError) Table() string {
	return e.table
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("version conflict: the current version is %v", e.Current[columnVersion])
}

// InvalidError is a write refused by the schema, with every problem found.
type InvalidError struct {
	Problems []schema.Problem
}

func (e *InvalidError) Error() string {
	problems := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		problems[i] = p.Path + ": " + p.Code
	}
	return "invalid write: " + strings.Join(problems, "; ")
}

// Is makes a refused write a failed constraint.
func (e *InvalidError) Is(target error) bool {
	return target == ErrConstraint
}

// ReferencedError is a delete refused because a record still points at the one deleted.
type ReferencedError struct {
	Table, Field string
}

func (e *ReferencedError) Error() string {
	return fmt.Sprintf("record still referenced by %s.%s", e.Table, e.Field)
}

// Is makes a refused delete a failed constraint.
func (e *ReferencedError) Is(target error) bool {
	return target == ErrConstraint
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
