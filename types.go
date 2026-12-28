package amer

import (
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Record is one row, by column name.
type Record = store.Record

// Tx is the write transaction of one request, usable until its function returns.
type Tx = store.Tx

// Change is one write of a record: Before is nil on create, After on delete. Author is who writes,
// nil when no request is behind the write.
type Change = store.Change

// Caller is who calls a function or writes: a visitor, or a user, SignedIn telling which, with their
// ID at the provider, their Roles and whether they are the Administrator.
type Caller = rules.Who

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

// InvalidError is a write refused by the schema; it matches ErrConstraint.
type InvalidError = store.InvalidError

// Problem is what is wrong with one field of a write.
type Problem = schema.Problem

// ReferencedError is a delete refused because a record still points at the one deleted.
type ReferencedError = store.ReferencedError

// ConflictError is a write made from a version of a record that is no longer the current one.
type ConflictError = store.ConflictError

// The failures a caller may tell apart.
var (
	ErrNotFound     = store.ErrNotFound
	ErrClosed       = store.ErrClosed
	ErrLocked       = store.ErrLocked
	ErrConstraint   = store.ErrConstraint
	ErrUnknownTable = store.ErrUnknownTable
)
