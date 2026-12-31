package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type tiledSchema struct {
	*fakeSchema
	current *schema.Schema
}

func (s tiledSchema) Current() (*schema.Schema, int) {
	return s.current, 7
}

func setupTiledSchema() *schema.Schema {
	return &schema.Schema{
		LastVersion: 2,
		Versions:    setupServedVersions(),
		APIs:        map[string][]schema.Version{"shop": setupShopVersions(schema.Operations())},
		Tables: map[string]*schema.Table{
			"items":  {Name: "items", API: true},
			"things": {Name: "things", API: true},
		},
	}
}

func withTiledSchema(config Config) Config {
	config.Schema = tiledSchema{fakeSchema: &fakeSchema{}, current: setupTiledSchema()}
	config.Records = &fakeRecords{}
	config.Versions = &fakeVersions{}
	return config
}

func setupTiledAPI(t *testing.T, config Config) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, withTiledSchema(config))
	return handler
}

func Test_server_tilejson_address(t *testing.T) {
	cases := []struct {
		name     string
		base     string
		origin   string
		target   string
		wantTile string
	}{
		{name: "the host the request comes to", target: "/api/table/items/tiles/a",
			wantTile: "http://localhost/api/table/items/tiles/a/{z}/{x}/{y}"},
		{name: "the query kept", target: "/api/table/items/tiles/a?search=words&fields=b",
			wantTile: "http://localhost/api/table/items/tiles/a/{z}/{x}/{y}?fields=b&search=words"},
		{name: "the public origin rather than the host", origin: "https://amer.example", target: "/api/table/items/tiles/a",
			wantTile: "https://amer.example/api/table/items/tiles/a/{z}/{x}/{y}"},
		{name: "the base path", base: testBase, target: testBase + "/api/table/items/tiles/a",
			wantTile: "http://localhost" + testBase + "/api/table/items/tiles/a/{z}/{x}/{y}"},
		{name: "a version", target: "/api/v1/table/a/tiles/title",
			wantTile: "http://localhost/api/v1/table/a/tiles/title/{z}/{x}/{y}"},
		{name: "a named API", target: "/shop/api/table/things/tiles/a",
			wantTile: "http://localhost/shop/api/table/things/tiles/a/{z}/{x}/{y}"},
		{name: "a named API under a version", target: "/shop/api/v2/table/things/tiles/name",
			wantTile: "http://localhost/shop/api/v2/table/things/tiles/name/{z}/{x}/{y}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupTiledAPI(t, Config{BasePath: c.base, PublicOrigin: c.origin, SignIn: &fakeSignIn{caller: callerAdmin},
				TileSources: &fakeTileSources{tiled: store.Tiled{SRID: 3857, Extent: setupExtent(0, nil)}}, Tiles: &fakeTileMaker{}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			var set TileSet
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &set))
			assert.Equal(t, []string{c.wantTile}, set.Tiles)
		})
	}
}

func Test_server_tilejson_fields(t *testing.T) {
	cases := []struct {
		name       string
		properties []schema.TileProperty
		wantFields map[string]string
	}{
		{name: "numbers", properties: []schema.TileProperty{{Name: "n", Type: schema.Integer}, {Name: "d", Type: schema.Decimal}},
			wantFields: map[string]string{"n": "Number or String", "d": "Number"}},
		{name: "a boolean", properties: []schema.TileProperty{{Name: "b", Type: schema.Boolean}},
			wantFields: map[string]string{"b": "Boolean"}},
		{name: "texts and dates", properties: []schema.TileProperty{{Name: "t", Type: schema.Text}, {Name: "day", Type: schema.Date}},
			wantFields: map[string]string{"t": "String", "day": "String"}},
		{name: "no field asked", wantFields: map[string]string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Field: "a", Properties: c.properties, Extent: setupExtent(0, nil)}}
			handler := setupTiledAPI(t, Config{SignIn: &fakeSignIn{caller: callerAdmin}, TileSources: sources, Tiles: &fakeTileMaker{}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/table/items/tiles/a", "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			var set TileSet
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &set))
			assert.Equal(t, []VectorLayer{{ID: "a", Fields: c.wantFields}}, set.VectorLayers)
		})
	}
}
