package store

import (
	"bytes"
	"fmt"
	"slices"
	"time"
	"uuid"
)

// InstantLayout is how an instant is stored, in UTC.
const InstantLayout = "2006-01-02T15:04:05.000Z"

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
}

func (c Change) clone() Change {
	c.Before, c.After = c.Before.clone(), c.After.clone()
	return c
}

func (r Record) clone() Record {
	if r == nil {
		return nil
	}
	copied := make(Record, len(r))
	for name, value := range r {
		if blob, ok := value.([]byte); ok {
			value = bytes.Clone(blob)
		}
		copied[name] = value
	}
	return copied
}

func formatInstant(t time.Time) string {
	return t.UTC().Format(InstantLayout)
}

func storedValue(value any) (any, bool) {
	switch v := value.(type) {
	case nil, int64, float64, string, []byte:
		return v, true
	case int:
		return int64(v), true
	case bool:
		if v {
			return int64(1), true
		}
		return int64(0), true
	case time.Time:
		return formatInstant(v), true
	default:
		return nil, false
	}
}

// normalize checks the column names and turns every value into its stored form.
func (t *table) normalize(values Record) (Record, error) {
	record := make(Record, len(values))
	for name, value := range values {
		if !t.known[name] && name != columnRowID {
			return nil, fmt.Errorf("%w: %q", ErrUnknownColumn, name)
		}
		stored, ok := storedValue(value)
		if !ok {
			return nil, fmt.Errorf("%w: column %q: unsupported value of type %T", ErrConstraint, name, value)
		}
		record[name] = stored
	}
	return record, nil
}

// input normalizes the values of a caller, who sets no system column beyond those allowed.
func (t *table) input(values Record, allowed ...string) (Record, error) {
	for _, name := range systemColumns {
		if _, set := values[name]; set && !slices.Contains(allowed, name) {
			return nil, fmt.Errorf("%w: column %q is set by the engine", ErrConstraint, name)
		}
	}
	return t.normalize(values)
}

func sameValue(a, b any) bool {
	blobA, isBlobA := a.([]byte)
	blobB, isBlobB := b.([]byte)
	if isBlobA || isBlobB {
		return isBlobA && isBlobB && bytes.Equal(blobA, blobB)
	}
	return a == b
}

func recordID(values Record) (string, error) {
	given, set := values[columnID]
	if !set {
		return uuid.NewV7().String(), nil
	}
	text, isText := given.(string)
	id, err := uuid.Parse(text)
	if !isText || err != nil || id.String() != text || id[6]>>4 != 7 || id[8]>>6 != 2 {
		return "", fmt.Errorf("%w: column %q: a version 7 UUID in lowercase canonical form is expected", ErrConstraint, columnID)
	}
	return text, nil
}
