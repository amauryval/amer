package store

import (
	"bytes"
	"encoding/json"
	"slices"
	"time"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// InstantLayout is how an instant is stored, in UTC.
const InstantLayout = schema.InstantLayout

// Record is one row, by column name.
type Record map[string]any

// Op is what a change does to a record.
type Op string

// The operations on a record.
const (
	Create Op = "create"
	Update Op = "update"
	Delete Op = "delete"
)

// Change is one write of a record: Before is nil on create, After on delete.
type Change struct {
	Table  string
	Op     Op
	Before Record
	After  Record
	Author *rules.Who // who writes, nil when no request is behind the write
}

func (c Change) clone() Change {
	c.Before, c.After, c.Author = c.Before.clone(), c.After.clone(), cloneCaller(c.Author)
	return c
}

func (r Record) clone() Record {
	if r == nil {
		return nil
	}
	copied := make(Record, len(r))
	for name, value := range r {
		switch v := value.(type) {
		case []byte:
			value = bytes.Clone(v)
		case json.RawMessage:
			value = slices.Clone(v)
		case []string:
			value = slices.Clone(v)
		}
		copied[name] = value
	}
	return copied
}

func formatInstant(t time.Time) string {
	return t.UTC().Format(InstantLayout)
}

func sameValue(a, b any) bool {
	switch v := a.(type) {
	case []byte:
		other, ok := b.([]byte)
		return ok && bytes.Equal(v, other)
	case json.RawMessage:
		other, ok := b.(json.RawMessage)
		return ok && bytes.Equal(v, other)
	case []string:
		other, ok := b.([]string)
		return ok && slices.Equal(v, other)
	}
	switch b.(type) {
	case []byte, json.RawMessage, []string:
		return false
	}
	return a == b
}
