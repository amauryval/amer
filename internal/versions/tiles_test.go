package versions

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	placesDefinition = `{"fields":[{"name":"heading","type":"text"},{"name":"secret","type":"text"},` +
		`{"name":"where","type":"geometry","shape":"point","srid":4326}],"api":true}`
	draftsDefinition = `{"fields":[{"name":"heading","type":"text"},` +
		`{"name":"where","type":"geometry","shape":"point","srid":4326}],"api":true}`
	placeNear = `{"type":"Point","coordinates":[1,1]}`
	placeFar  = `{"type":"Point","coordinates":[50,50]}`
)

var (
	servedAt      = []struct{ api, version string }{{"", "v1"}, {"shop", ""}}
	placesContent = schema.VersionContent{On: true, Tables: []schema.VersionTable{
		{Name: "a", Table: "places", Allows: schema.Operations(), Fields: []schema.VersionField{
			{Name: "title", Field: "heading"}, {Name: "location", Field: "where"},
		}},
		{Name: "b", Table: "drafts", Allows: []string{schema.OpCreate, schema.OpUpdate}, Fields: []schema.VersionField{
			{Name: "title", Field: "heading"}, {Name: "location", Field: "where"},
		}},
	}}
)

func setupPlaces(tb testing.TB, s *store.Store) map[string]string {
	tb.Helper()
	setupTable(tb, s, "places", placesDefinition)
	setupTable(tb, s, "drafts", draftsDefinition)
	require.Equal(tb, "v1", setupCreateVersion(tb, s))
	setupVersion(tb, s, "v1", placesContent)
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{API: "shop", Create: true, Put: &placesContent}})
	first := setupCreate(tb, s, "places", store.Record{"heading": "first", "secret": "zebra",
		"where": json.RawMessage(placeNear)})
	second := setupCreate(tb, s, "places", store.Record{"heading": "second", "secret": "hidden",
		"where": json.RawMessage(placeFar)})
	return map[string]string{"first": first, "second": second}
}

func propertyNames(properties []schema.TileProperty) []string {
	var names []string
	for _, property := range properties {
		names = append(names, property.Name)
	}
	return names
}

func Test_Access_Tiled(t *testing.T) {
	cases := []struct {
		name      string
		params    url.Values
		wantProps []string
		wantCount int64
	}{
		{name: "a filter and fields under their served names", params: url.Values{"filter[title]": {"first"}, "fields": {"title"}},
			wantProps: []string{"title"}, wantCount: 1},
		{name: "every record under the served geometry", wantCount: 2},
		{name: "a search on a served text", params: url.Values{"search": {"first"}}, wantCount: 1},
		{name: "a search on a text left out of the version", params: url.Values{"search": {"zebra"}}},
	}
	for _, at := range servedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				setupPlaces(t, s)

				tiled, err := setupAt(s, at.api, at.version).Tiled(context.Background(), "a", "location", admin, c.params)

				require.NoError(t, err)
				assert.Equal(t, "location", tiled.Field)
				assert.Equal(t, c.wantProps, propertyNames(tiled.Properties))
				count, _, err := tiled.Extent(context.Background())
				require.NoError(t, err)
				assert.Equal(t, c.wantCount, count)
			})
		}
	}
}

func Test_Access_TiledRefused(t *testing.T) {
	cases := []struct {
		name     string
		table    string
		field    string
		params   url.Values
		wantErr  error
		wantPath string
	}{
		{name: "the real name of a table", table: "places", field: "location", wantErr: store.ErrNotFound},
		{name: "a table not served", table: "nope", field: "location", wantErr: store.ErrNotFound},
		{name: "a table served without read", table: "b", field: "location", wantErr: store.ErrNotFound},
		{name: "the real name of a geometry field", table: "a", field: "where", wantErr: store.ErrNotFound},
		{name: "a field left out of the version in fields", table: "a", field: "location",
			params: url.Values{"fields": {"secret"}}, wantPath: "fields"},
		{name: "the real name of a renamed field in fields", table: "a", field: "location",
			params: url.Values{"fields": {"heading"}}, wantPath: "fields"},
		{name: "a real field in a filter", table: "a", field: "location",
			params: url.Values{"filter[heading]": {"first"}}, wantPath: "filter[heading]"},
	}
	for _, at := range servedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				setupPlaces(t, s)

				_, err := setupAt(s, at.api, at.version).Tiled(context.Background(), c.table, c.field, admin, c.params)

				if c.wantErr != nil {
					require.ErrorIs(t, err, c.wantErr)
					return
				}
				problems := setupProblemsOf(t, err)
				require.Len(t, problems, 1)
				assert.Equal(t, c.wantPath, problems[0].Path)
				assert.Equal(t, schema.CodeUnknown, problems[0].Code)
			})
		}
	}
}
