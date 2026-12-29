package store

import (
	"context"
	"errors"
)

// ErrSchemaMoved is a read or a write bound to a schema that is no longer in place: nothing of it ran.
var ErrSchemaMoved = errors.New("the schema changed meanwhile")

type boundKey struct{}

// AtSchema binds the records read or applied under ctx to the schema of that version, whose names the
// request is written in.
func AtSchema(ctx context.Context, version int) context.Context {
	return context.WithValue(ctx, boundKey{}, version)
}

// bound fails when ctx is bound to another schema than the catalog's.
func (c *catalog) bound(ctx context.Context) error {
	if version, ok := ctx.Value(boundKey{}).(int); ok && version != c.version {
		return ErrSchemaMoved
	}
	return nil
}
