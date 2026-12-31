package versions

import (
	"context"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/store"
)

// Exports reads a whole table, by its real names.
type Exports interface {
	Export(ctx context.Context, table string, who rules.Who, params url.Values,
		fn func(context.Context, store.Export) error) error
}

// Export reads the whole table served under that name, its columns under the names served.
func (a Access) Export(ctx context.Context, name string, who rules.Who, params url.Values,
	fn func(context.Context, store.Export) error,
) error {
	asIs := func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.Exports.Export(ctx, name, who, params, fn)
	}
	_, err := atOneState(ctx, a, asIs, func(ctx context.Context, n Names) (struct{}, error) {
		t := n.read(name)
		real := n.params(t, params)
		n.searched(t, who, params, real)
		err := a.Exports.Export(ctx, t.real, who, real, func(ctx context.Context, export store.Export) error {
			export.Query.Columns = t.columns(export.Query.Columns)
			export.Query.Geometries = t.columns(export.Query.Geometries)
			return fn(ctx, export)
		})
		return struct{}{}, t.readFailure(err)
	})
	return err
}

// columns keeps those the version serves, under its names.
func (t table) columns(real []rules.ExportColumn) []rules.ExportColumn {
	var served []rules.ExportColumn
	for _, column := range real {
		if as, ok := t.served[column.Field.Name]; ok {
			served = append(served, rules.ExportColumn{Name: as, Field: column.Field})
		}
	}
	return served
}
