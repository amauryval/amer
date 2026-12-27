package amer

import "github.com/amauryval/amer/internal/store"

// Record is one row, by column name.
type Record = store.Record

// Tx is the write transaction of one request, usable until its function returns.
type Tx = store.Tx

// Change is one write of a record: Before is nil on create, After on delete.
type Change = store.Change

// Op is what a change does to a record.
type Op = store.Op

// The operations on a record.
const (
	Create = store.Create
	Update = store.Update
	Delete = store.Delete
)

// Hook is called around the writes of one table. Before runs inside the transaction and may
// complete Change.After, write through the Tx or refuse; After runs once committed.
type Hook = store.Hook

// Refusal is what a hook or a function returns to refuse with a code.
type Refusal = store.Refusal

// ConflictError is a write made from a version of a record that is no longer the current one.
type ConflictError = store.ConflictError

// The failures a caller may tell apart.
var (
	ErrNotFound      = store.ErrNotFound
	ErrClosed        = store.ErrClosed
	ErrLocked        = store.ErrLocked
	ErrConstraint    = store.ErrConstraint
	ErrUnknownTable  = store.ErrUnknownTable
	ErrUnknownColumn = store.ErrUnknownColumn
)
