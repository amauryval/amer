package versions

import (
	"context"
	"net/url"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func setupExporting(s *store.Store, api, version string) Access {
	access := setupAt(s, api, version)
	access.Exports = s
	return access
}

func readExport(t *testing.T, access Access, table string, who rules.Who, params url.Values) ([]string, []string, error) {
	t.Helper()
	var columns, titles []string
	err := access.Export(context.Background(), table, who, params, func(ctx context.Context, export store.Export) error {
		for _, column := range export.Query.Columns {
			columns = append(columns, column.Name)
		}
		titleAt := slices.IndexFunc(export.Query.Columns, func(c rules.ExportColumn) bool { return c.Name == "title" })
		count, err := export.Count(ctx)
		if err != nil {
			return err
		}
		var seen int64
		err = export.Each(ctx, export.Query.Columns, func(values []any) error {
			seen++
			if titleAt >= 0 {
				titles = append(titles, values[titleAt].(string))
			}
			return nil
		})
		assert.Equal(t, count, seen)
		return err
	})
	return columns, titles, err
}

func noExport(context.Context, store.Export) error { return nil }

func Test_Access_Export(t *testing.T) {
	everyColumn := []string{"id", "created_at", "updated_at", "title", "location"}
	cases := []struct {
		name        string
		params      url.Values
		wantColumns []string
		wantTitles  []string
	}{
		{name: "every record, the fields the version serves", wantColumns: everyColumn,
			wantTitles: []string{"second", "first"}},
		{name: "a filter under the served name", params: url.Values{"filter[title]": {"first"}},
			wantColumns: everyColumn, wantTitles: []string{"first"}},
		{name: "fields under their served names, in their order", params: url.Values{"fields": {"location,title"}},
			wantColumns: []string{"location", "title"}, wantTitles: []string{"second", "first"}},
		{name: "a sort on a served name", params: url.Values{"sort": {"title"}},
			wantColumns: everyColumn, wantTitles: []string{"first", "second"}},
	}
	for _, at := range servedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				setupPlaces(t, s)

				columns, titles, err := readExport(t, setupExporting(s, at.api, at.version), "a", admin, c.params)

				require.NoError(t, err)
				assert.Equal(t, c.wantColumns, columns)
				assert.Equal(t, c.wantTitles, titles)
			})
		}
	}
}

func Test_Access_ExportRefused(t *testing.T) {
	cases := []struct {
		name     string
		params   url.Values
		wantPath string
	}{
		{name: "a field left out of the version in fields", params: url.Values{"fields": {"secret"}}, wantPath: "fields"},
		{name: "the real name of a renamed field in fields", params: url.Values{"fields": {"heading"}}, wantPath: "fields"},
		{name: "a real field in a filter", params: url.Values{"filter[heading]": {"first"}}, wantPath: "filter[heading]"},
		{name: "a limit", params: url.Values{"limit": {"1"}}, wantPath: "limit"},
		{name: "a cursor", params: url.Values{"cursor": {"x"}}, wantPath: "cursor"},
		{name: "an include", params: url.Values{"include": {"x"}}, wantPath: "include"},
	}
	for _, at := range servedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				setupPlaces(t, s)

				err := setupExporting(s, at.api, at.version).Export(context.Background(), "a", admin, c.params, noExport)

				problems := setupProblemsOf(t, err)
				require.Len(t, problems, 1)
				assert.Equal(t, c.wantPath, problems[0].Path)
				assert.Equal(t, schema.CodeUnknown, problems[0].Code)
			})
		}
	}
}

func Test_Access_ExportAsList(t *testing.T) {
	cases := []struct {
		name    string
		table   string
		who     rules.Who
		wantErr error
	}{
		{name: "an administrator on a table served", table: "a", who: admin},
		{name: "a visitor on a table served, not open to it", table: "a", who: visitor, wantErr: store.ErrNotFound},
		{name: "a visitor on a table served without read", table: "b", who: visitor, wantErr: store.ErrNotFound},
		{name: "an administrator on a table not served", table: "nope", who: admin, wantErr: store.ErrNotFound},
		{name: "an administrator on the real name of a table", table: "places", who: admin, wantErr: store.ErrNotFound},
	}
	for _, at := range servedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				setupPlaces(t, s)
				access := setupExporting(s, at.api, at.version)

				_, listErr := access.List(context.Background(), c.table, c.who, nil)
				exportErr := access.Export(context.Background(), c.table, c.who, nil, noExport)

				if c.wantErr == nil {
					require.NoError(t, listErr)
					require.NoError(t, exportErr)
					return
				}
				require.ErrorIs(t, listErr, c.wantErr)
				assert.ErrorIs(t, exportErr, c.wantErr)
			})
		}
	}
}
