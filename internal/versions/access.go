package versions

import (
	"context"
	"errors"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Source gives the schema in place and its version, read together.
type Source interface {
	Current() (*schema.Schema, int)
}

// Records reads the records of the tables, by their real names.
type Records interface {
	List(ctx context.Context, table string, who rules.Who, params url.Values) (store.Page, error)
	Find(ctx context.Context, table, id string, who rules.Who, params url.Values) (store.Item, error)
}

// Writes applies writes made in the real names, all or none.
type Writes interface {
	Apply(ctx context.Context, by rules.Who, writes []store.Write) ([]store.Record, error)
}

// Tiles reads what the tiles of a geometry field are made of, by the real names.
type Tiles interface {
	Tiled(ctx context.Context, table, field string, who rules.Who, params url.Values) (store.Tiled, error)
}

// Access reads and writes the records by the names of one version of an API, the current one of the
// main API by those of the tables. A version that does not exist, or switched off, is
// store.ErrNotFound.
type Access struct {
	API     string // "" the main one
	Version string // "" the current one
	Source  Source
	Records Records
	Writes  Writes
	Tiles   Tiles
	Exports Exports
}

// atOneState runs a request under one state of the schema, again when it moved: as it is for the
// version following the tables while it allows everything, translated for one which restricts or
// keeps its names, which it may become meanwhile.
func atOneState[T any](ctx context.Context, a Access,
	asIs func(context.Context) (T, error), translated func(context.Context, Names) (T, error),
) (T, error) {
	for {
		current, at := a.Source.Current()
		bound := store.AtSchema(ctx, at)
		var answer T
		var err error
		_, standing := current.Named(a.API, a.Version)
		if standing == schema.CurrentVersion && !current.Restricts() {
			answer, err = asIs(bound)
		} else if names, ok := a.names(current, standing); ok {
			answer, err = translated(bound, names)
		} else {
			return answer, store.ErrNotFound
		}
		if !errors.Is(err, store.ErrSchemaMoved) {
			return answer, err
		}
	}
}

func (a Access) names(current *schema.Schema, standing schema.Standing) (Names, bool) {
	if standing == schema.CurrentVersion {
		return ofTables(current), true
	}
	return Of(current, a.API, a.Version)
}

// List reads one page of the table served under that name.
func (a Access) List(ctx context.Context, name string, who rules.Who, params url.Values) (store.Page, error) {
	asIs := func(ctx context.Context) (store.Page, error) { return a.Records.List(ctx, name, who, params) }
	return atOneState(ctx, a, asIs, func(ctx context.Context, n Names) (store.Page, error) {
		t := n.read(name)
		real := n.params(t, params)
		n.searched(t, who, params, real)
		page, err := a.Records.List(ctx, t.real, who, real)
		if err != nil {
			return store.Page{}, t.readFailure(err)
		}
		page.Items, page.Included = t.records(page.Items), n.includedRecords(page.Included)
		return page, nil
	})
}

// Find reads one record of the table served under that name.
func (a Access) Find(ctx context.Context, name, id string, who rules.Who, params url.Values) (store.Item, error) {
	asIs := func(ctx context.Context) (store.Item, error) { return a.Records.Find(ctx, name, id, who, params) }
	return atOneState(ctx, a, asIs, func(ctx context.Context, n Names) (store.Item, error) {
		t := n.read(name)
		item, err := a.Records.Find(ctx, t.real, id, who, n.params(t, params))
		if err != nil {
			return store.Item{}, t.readFailure(err)
		}
		item.Item, item.Included = t.record(item.Item), n.includedRecords(item.Included)
		return item, nil
	})
}

// Tiled reads the tiles of a geometry field of the table served under that name, the field and its
// properties under theirs.
func (a Access) Tiled(ctx context.Context, name, field string, who rules.Who, params url.Values) (store.Tiled, error) {
	asIs := func(ctx context.Context) (store.Tiled, error) { return a.Tiles.Tiled(ctx, name, field, who, params) }
	return atOneState(ctx, a, asIs, func(ctx context.Context, n Names) (store.Tiled, error) {
		t := n.read(name)
		real := n.params(t, params)
		n.searched(t, who, params, real)
		tiled, err := a.Tiles.Tiled(ctx, t.real, t.realField(field), who, real)
		if err != nil {
			return store.Tiled{}, t.readFailure(err)
		}
		tiled.Field = field
		for i, property := range tiled.Properties {
			tiled.Properties[i].Name = t.servedField(property.Name)
		}
		return tiled, nil
	})
}

// Apply runs writes made in the served names.
func (a Access) Apply(ctx context.Context, by rules.Who, writes []store.Write) ([]store.Record, error) {
	asIs := func(ctx context.Context) ([]store.Record, error) { return a.Writes.Apply(ctx, by, writes) }
	return atOneState(ctx, a, asIs, func(ctx context.Context, n Names) ([]store.Record, error) {
		if err := n.allowed(by, writes); err != nil {
			return nil, err
		}
		tables, real := make([]table, len(writes)), make([]store.Write, len(writes))
		for i, write := range writes {
			tables[i] = n.asked(write.Table)
			write.Table, write.Values = tables[i].real, tables[i].values(write.Values)
			real[i] = write
		}
		records, err := a.Writes.Apply(ctx, by, real)
		var failed *store.WriteError
		if errors.As(err, &failed) {
			return nil, &store.WriteError{Index: failed.Index, Err: n.writeFailure(tables[failed.Index], failed.Err)}
		}
		if err != nil {
			return nil, err
		}
		for i := range records {
			records[i] = tables[i].record(records[i])
		}
		return records, nil
	})
}

// NotAllowedError is a write a version does not allow on the table, Allows being what it does.
type NotAllowedError struct {
	Allows []string
}

func (e *NotAllowedError) Error() string {
	return "operation not allowed by the API"
}

// allowed refuses the first write of an operation not allowed. A table whose API is off, or not to
// be read by who writes, is left to the rights, which have it absent.
func (n Names) allowed(by rules.Who, writes []store.Write) error {
	for i, write := range writes {
		served, ok := n.content.Table(write.Table)
		if !ok || served.Allowing(string(write.Op)) {
			continue
		}
		real := n.schema.Tables[served.Table]
		if _, seen := rules.Read(n.schema, served.Table, by); seen && real.API {
			return &store.WriteError{Index: i, Err: &NotAllowedError{Allows: served.Allows}}
		}
	}
	return nil
}
