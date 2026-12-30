package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const tileNear = `{"type":"Point","coordinates":[1.5,1.5]}`

func setupTileItems(tb testing.TB) (*Store, map[string]string) {
	tb.Helper()
	s := setupBoxTable(tb, fieldTitle, setupGeometry("a", "point", 4326),
		setupGeometry("c", "polygon", 4326), setupGeometry("d", "geometrycollection", 4326))
	records := []Record{
		{"title": "p", "a": json.RawMessage(boxPoint)},
		{"title": "q", "a": json.RawMessage(tileNear)},
		{"title": "r", "a": json.RawMessage(boxFar)},
		{"title": "g", "c": json.RawMessage(boxPolygon)},
		{"title": "m", "d": json.RawMessage(boxCollection)},
		{"title": "e", "d": json.RawMessage(boxEmpty)},
		{"title": "n"},
	}
	titles := map[string]string{}
	for _, values := range records {
		titles[setupCreatedID(tb, s, "items", values)] = values["title"].(string)
	}
	return s, titles
}

func setupTileObjects(tb testing.TB, s *Store, who rules.Who, field string, window schema.Window, query string) []schema.TileObject {
	tb.Helper()
	tiled, err := s.Tiled(context.Background(), "items", field, who, setupBoxParams(tb, query))
	require.NoError(tb, err)
	var objects []schema.TileObject
	require.NoError(tb, tiled.Read(context.Background(), window, func(object schema.TileObject) error {
		objects = append(objects, object)
		return nil
	}))
	return objects
}

func setupTileReads(tb testing.TB, s *Store, who rules.Who, titles map[string]string, field string, window schema.Window, query string) []string {
	tb.Helper()
	var reads []string
	for _, object := range setupTileObjects(tb, s, who, field, window, query) {
		name := titles[object.ID]
		if object.Geometry == "" {
			name = fmt.Sprintf("%s x%d", name, object.Count)
		}
		reads = append(reads, name)
	}
	return reads
}

func Test_Store_Tiled_Objects(t *testing.T) {
	near := &schema.Box{XMin: 0, XMax: 10, YMin: 0, YMax: 10}
	wide := &schema.Box{XMin: 0, XMax: 20, YMin: 0, YMax: 20}
	far := &schema.Box{XMin: 40, XMax: 60, YMin: 40, YMax: 60}
	cases := []struct {
		name  string
		field string
		area  *schema.Box
		pixel float64
		query string
		want  []string
	}{
		{name: "every object read without a pixel", field: "a", want: []string{"p", "q", "r"}},
		{name: "none outside the window", field: "a", area: near, want: []string{"p", "q"}},
		{name: "the objects smaller than a pixel merged", field: "a", area: near, pixel: 1, want: []string{"p x2"}},
		{name: "a lone object smaller than a pixel read whole", field: "a", area: far, pixel: 1, want: []string{"r"}},
		{name: "an object larger than a pixel read whole", field: "c", area: wide, pixel: 1, want: []string{"g"}},
		{name: "a field of nulls read as nothing", field: "c", want: []string{"g"}},
		{name: "a collection read whole", field: "d", pixel: 1, want: []string{"m"}},
		{name: "merged and whole together", field: "a", pixel: 1, want: []string{"p x2", "r"}},
		{name: "a bbox filter applies", field: "a", query: "filter[a][bbox]=0,0,2,2", want: []string{"p", "q"}},
		{name: "a bbox filter applies to merged objects", field: "a", query: "filter[a][bbox]=40,40,60,60", pixel: 1,
			want: []string{"r"}},
		{name: "a search applies", field: "a", query: "search=q", want: []string{"q"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, titles := setupTileItems(t)
			window := schema.Window{Area: c.area, PixelX: c.pixel, PixelY: c.pixel}

			reads := setupTileReads(t, s, rules.Who{Administrator: true}, titles, c.field, window, c.query)

			assert.ElementsMatch(t, c.want, reads)
		})
	}
}

func Test_Store_Tiled_Counts(t *testing.T) {
	near := &schema.Box{XMin: 0, XMax: 10, YMin: 0, YMax: 10}
	cases := []struct {
		name  string
		field string
		area  *schema.Box
		pixel float64
		want  int64
	}{
		{name: "one per record without a pixel", field: "a", want: 3},
		{name: "the records merged", field: "a", pixel: 1, want: 3},
		{name: "the records of a window merged", field: "a", area: near, pixel: 1, want: 2},
		{name: "a collection counted once", field: "d", pixel: 1, want: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupTileItems(t)
			window := schema.Window{Area: c.area, PixelX: c.pixel, PixelY: c.pixel}

			var total int64
			for _, object := range setupTileObjects(t, s, rules.Who{Administrator: true}, c.field, window, "") {
				total += object.Count
			}

			assert.Equal(t, c.want, total)
		})
	}
}

func Test_Store_Tiled_Layer(t *testing.T) {
	cases := []struct {
		name   string
		first  string
		second string
		same   bool
	}{
		{name: "the same filters in another order", first: "filter[a][bbox]=0,0,2,2&search=p",
			second: "search=p&filter[a][bbox]=0,0,2,2", same: true},
		{name: "other filters", first: "filter[a][bbox]=0,0,2,2", second: "filter[a][bbox]=0,0,9,9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupTileItems(t)
			who := rules.Who{Administrator: true}

			first, err := s.Tiled(context.Background(), "items", "a", who, setupBoxParams(t, c.first))
			require.NoError(t, err)
			second, err := s.Tiled(context.Background(), "items", "a", who, setupBoxParams(t, c.second))
			require.NoError(t, err)

			assert.Equal(t, 4326, first.SRID)
			if c.same {
				assert.Equal(t, first.Key, second.Key)
				return
			}
			assert.NotEqual(t, first.Key, second.Key)
		})
	}
}

func Test_Store_Tiled_Errors(t *testing.T) {
	cases := []struct {
		name        string
		table       string
		field       string
		query       string
		wantInvalid bool
	}{
		{name: "an unknown table", table: "nope", field: "a"},
		{name: "an unknown field", table: "items", field: "nope"},
		{name: "a text field is no geometry", table: "items", field: "title"},
		{name: "a refused parameter", table: "items", field: "a", query: "sort=title", wantInvalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupTileItems(t)

			_, err := s.Tiled(context.Background(), c.table, c.field, rules.Who{Administrator: true}, setupBoxParams(t, c.query))

			if c.wantInvalid {
				var invalid *InvalidError
				assert.ErrorAs(t, err, &invalid)
				return
			}
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}

const extentTolerance = 1e-3

func Test_Store_Tiled_Extent(t *testing.T) {
	cases := []struct {
		name    string
		field   string
		query   string
		want    int64
		wantBox *schema.Box
	}{
		{name: "every record with a geometry", field: "a", want: 3, wantBox: &schema.Box{XMin: 1, XMax: 50, YMin: 1, YMax: 50}},
		{name: "the records of a filter", field: "a", query: "filter[a][bbox]=0,0,2,2", want: 2,
			wantBox: &schema.Box{XMin: 1, XMax: 1.5, YMin: 1, YMax: 1.5}},
		{name: "the records of a search", field: "a", query: "search=q", want: 1,
			wantBox: &schema.Box{XMin: 1.5, XMax: 1.5, YMin: 1.5, YMax: 1.5}},
		{name: "the records of a filter and a search", field: "a", query: "filter[a][bbox]=0,0,2,2&search=p", want: 1,
			wantBox: &schema.Box{XMin: 1, XMax: 1, YMin: 1, YMax: 1}},
		{name: "the records with no geometry not counted", field: "c", want: 1,
			wantBox: &schema.Box{XMin: 0, XMax: 10, YMin: 0, YMax: 10}},
		{name: "none gives 0 and no box", field: "a", query: "filter[a][bbox]=100,100,200,200"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupTileItems(t)
			tiled, err := s.Tiled(context.Background(), "items", c.field, rules.Who{Administrator: true}, setupBoxParams(t, c.query))
			require.NoError(t, err)

			count, box, err := tiled.Extent(context.Background())

			require.NoError(t, err)
			assert.Equal(t, c.want, count)
			if c.wantBox == nil {
				assert.Nil(t, box)
				return
			}
			assertBox(t, c.wantBox, box)
		})
	}
}

func Test_Store_Tiled_Cancelled(t *testing.T) {
	s, _ := setupTileItems(t)
	tiled, err := s.Tiled(context.Background(), "items", "a", rules.Who{Administrator: true}, setupBoxParams(t, ""))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	visited := 0

	err = tiled.Read(ctx, schema.Window{}, func(schema.TileObject) error {
		visited++
		return nil
	})

	assert.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, visited)
}

func assertBox(tb testing.TB, want, got *schema.Box) {
	tb.Helper()
	require.NotNil(tb, got)
	assert.InDelta(tb, want.XMin, got.XMin, extentTolerance)
	assert.InDelta(tb, want.XMax, got.XMax, extentTolerance)
	assert.InDelta(tb, want.YMin, got.YMin, extentTolerance)
	assert.InDelta(tb, want.YMax, got.YMax, extentTolerance)
}

func setupTileValues(tb testing.TB) (*Store, map[string]string) {
	tb.Helper()
	s := setupBoxTable(tb, fieldTitle, `{"name":"note","type":"text"}`, `{"name":"flag","type":"boolean"}`,
		setupGeometry("a", "point", 4326))
	records := []Record{
		{"title": "p", "note": "", "flag": true, "a": json.RawMessage(boxPoint)},
		{"title": "q", "note": "x", "flag": false, "a": json.RawMessage(tileNear)},
		{"title": "r", "note": strings.Repeat("x", 250), "a": json.RawMessage(boxFar)},
		{"title": "s", "note": strings.Repeat("é", 250), "a": json.RawMessage(boxFar)},
		{"title": "t", "a": json.RawMessage(boxFar)},
	}
	titles := map[string]string{}
	for _, values := range records {
		titles[setupCreatedID(tb, s, "items", values)] = values["title"].(string)
	}
	return s, titles
}

func setupTileValuesOf(tb testing.TB, s *Store, titles map[string]string, query string, window schema.Window) map[string][]any {
	tb.Helper()
	values := map[string][]any{}
	for _, object := range setupTileObjects(tb, s, rules.Who{Administrator: true}, "a", window, query) {
		name := titles[object.ID]
		if object.Geometry == "" {
			name = fmt.Sprintf("%s x%d", name, object.Count)
		}
		values[name] = object.Values
	}
	return values
}

func Test_Store_Tiled_Values(t *testing.T) {
	near := &schema.Box{XMin: 0, XMax: 10, YMin: 0, YMax: 10}
	cases := []struct {
		name  string
		query string
		area  *schema.Box
		pixel float64
		want  map[string][]any
	}{
		{name: "the values in the order asked", query: "fields=flag,title", want: map[string][]any{"p": {true, "p"}}},
		{name: "a boolean is a bool, false too", query: "fields=flag", want: map[string][]any{"p": {true}, "q": {false}}},
		{name: "a text cut at 200 characters", query: "fields=note", want: map[string][]any{"r": {strings.Repeat("x", 200)}}},
		{name: "an accented text cut at 200 characters", query: "fields=note",
			want: map[string][]any{"s": {strings.Repeat("é", 200)}}},
		{name: "an empty text and a null read as nil", query: "fields=note,flag",
			want: map[string][]any{"p": {nil, true}, "t": {nil, nil}}},
		{name: "a merged object has nil values", query: "fields=flag,title", area: near, pixel: 1,
			want: map[string][]any{"p x2": {nil, nil}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, titles := setupTileValues(t)
			window := schema.Window{Area: c.area, PixelX: c.pixel, PixelY: c.pixel}

			values := setupTileValuesOf(t, s, titles, c.query, window)

			for name, want := range c.want {
				assert.Equal(t, want, values[name], name)
			}
		})
	}
}

func Test_Store_Tiled_Moved(t *testing.T) {
	s, _ := setupTileItems(t)
	tiled, err := s.Tiled(context.Background(), "items", "a", rules.Who{Administrator: true}, setupBoxParams(t, ""))
	require.NoError(t, err)
	setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326), setupGeometry("c", "polygon", 4326),
		setupGeometry("d", "geometrycollection", 4326), `{"name":"e","type":"text"}`)

	err = tiled.Read(context.Background(), schema.Window{}, func(schema.TileObject) error { return nil })

	assert.ErrorIs(t, err, ErrSchemaMoved)
	_, _, err = tiled.Extent(context.Background())
	assert.ErrorIs(t, err, ErrSchemaMoved)
}
