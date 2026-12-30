package tiles

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

var (
	propertiesText    = []schema.TileProperty{{Name: "t", Type: schema.Text}}
	propertiesInteger = []schema.TileProperty{{Name: "n", Type: schema.Integer}}
	propertiesTyped   = []schema.TileProperty{
		{Name: "t", Type: schema.Text},
		{Name: "n", Type: schema.Integer},
		{Name: "d", Type: schema.Decimal},
		{Name: "b", Type: schema.Boolean},
	}
)

func withValues(object schema.TileObject, values ...any) schema.TileObject {
	object.Values = values
	return object
}

func setupProperties(t *testing.T, tile Tile, properties []schema.TileProperty,
	objects ...schema.TileObject) (*fakeSource, []decodedLayer) {
	t.Helper()
	f := setupFake(objects)
	layer := setupLayer(3857, f.source)
	layer.Properties = properties
	return f, decodeTile(setupMake(t, shared, layer, tile))
}

func propsOf(layers []decodedLayer) []map[string]any {
	var props []map[string]any
	for _, layer := range layers {
		for _, feature := range layer.features {
			props = append(props, feature.props)
		}
	}
	return props
}

func Test_Render_Properties(t *testing.T) {
	zoomed := Tile{Z: 18, X: 1 << 17, Y: 1 << 17}
	t.Run("the properties are in the tile with their types", func(t *testing.T) {
		_, layers := setupProperties(t, zoomed, propertiesTyped,
			withValues(setupPoint("a", 10, -10), "x", int64(3), 1.5, true))
		assert.ElementsMatch(t, []map[string]any{{"id": "a", "t": "x", "n": int64(3), "d": 1.5, "b": true}},
			propsOf(layers))
	})
	t.Run("an empty property is left out", func(t *testing.T) {
		_, layers := setupProperties(t, zoomed, propertiesTyped,
			withValues(setupPoint("a", 10, -10), nil, nil, nil, nil))
		assert.ElementsMatch(t, []map[string]any{{"id": "a"}}, propsOf(layers))
	})
	t.Run("a merged object carries only its id and count", func(t *testing.T) {
		_, layers := setupProperties(t, Tile{}, propertiesTyped,
			withValues(setupPoint("a", 1000, 1000), "x", int64(3), 1.5, true),
			withValues(setupPoint("b", 2000, 2000), "y", int64(4), 2.5, false))
		feature := setupOnly(t, layers)
		assert.ElementsMatch(t, []string{"id", "count"}, mapKeys(feature.props))
		assert.Equal(t, int64(2), feature.props["count"])
	})
	t.Run("the parts of a collection keep their properties", func(t *testing.T) {
		_, layers := setupProperties(t, Tile{}, propertiesText,
			withValues(setupShape("a", geometryCollection), "x"))
		assert.ElementsMatch(t, []map[string]any{{"id": "a", "t": "x"}, {"id": "a", "t": "x"}}, propsOf(layers))
	})
	t.Run("a property name holding a quote is harmless", func(t *testing.T) {
		_, layers := setupProperties(t, zoomed, []schema.TileProperty{{Name: "it's", Type: schema.Text}},
			withValues(setupPoint("a", 10, -10), "x"))
		assert.ElementsMatch(t, []map[string]any{{"id": "a", "it's": "x"}}, propsOf(layers))
	})
}

func Test_Render_Integers(t *testing.T) {
	cases := []struct {
		name    string
		objects []schema.TileObject
		want    []map[string]any
	}{
		{name: "an integer beyond 2^53 makes its field texts for the tile",
			objects: []schema.TileObject{
				withValues(setupPoint("a", 10, -10), int64(1<<53+1)),
				withValues(setupPoint("b", 20, -20), int64(7)),
			},
			want: []map[string]any{{"id": "a", "n": "9007199254740993"}, {"id": "b", "n": "7"}}},
		{name: "a negative integer beyond -2^53 makes its field texts for the tile",
			objects: []schema.TileObject{
				withValues(setupPoint("a", 10, -10), int64(-(1<<53)-1)),
				withValues(setupPoint("b", 20, -20), int64(7)),
			},
			want: []map[string]any{{"id": "a", "n": "-9007199254740993"}, {"id": "b", "n": "7"}}},
		{name: "an integer of 2^53 stays a number",
			objects: []schema.TileObject{
				withValues(setupPoint("a", 10, -10), int64(1<<53)),
				withValues(setupPoint("b", 20, -20), int64(-(1 << 53))),
			},
			want: []map[string]any{{"id": "a", "n": int64(1 << 53)}, {"id": "b", "n": int64(-(1 << 53))}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, layers := setupProperties(t, Tile{Z: 18, X: 1 << 17, Y: 1 << 17}, propertiesInteger, c.objects...)
			assert.ElementsMatch(t, c.want, propsOf(layers))
		})
	}
}

func Test_Render_Heavy(t *testing.T) {
	f, layers := setupProperties(t, Tile{}, propertiesText,
		withValues(setupShape("f", geometryLargeSquare), strings.Repeat("x", 1_200_000)),
		withValues(setupPoint("a", 1000, 1000), "small"),
		withValues(setupPoint("b", 2000, 2000), "small"))
	require.Len(t, layers, 1)
	var weights []int64
	for _, feature := range layers[0].features {
		assert.NotContains(t, feature.props, "t")
		assert.Contains(t, []any{"f", "a", "b"}, feature.props["id"])
		weights = append(weights, feature.weight())
	}
	assert.ElementsMatch(t, []int64{1, 2}, weights)
	assert.Equal(t, int64(1), f.calls.Load())
}
