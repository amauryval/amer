package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const tileOutside = `{"type":"Point","coordinates":[90,90]}`

func setupVisitorItems(tb testing.TB) (*Store, map[string]string) {
	tb.Helper()
	s := setupStore(tb, setupChangeOptions(tb))
	definition := `{"fields":[` + fieldTitle + `,` + setupGeometry("a", "point", 4326) + `,` +
		setupGeometry("c", "polygon", 4326) + `],"api":true,"public":{"fields":["title","a"],"where":{"title":"open"}}}`
	setupChanged(tb, s, setupPutJSON(tb, setupVersion(tb, s), "items", definition))
	setupApply(tb, s, "private", fieldTitle, setupGeometry("a", "point", 4326))
	records := []Record{
		{"title": "open", "a": json.RawMessage(boxPoint)},
		{"title": "open", "a": json.RawMessage(boxFar)},
		{"title": "closed", "a": json.RawMessage(boxPoint)},
		{"title": "closed", "a": json.RawMessage(tileOutside)},
	}
	titles := map[string]string{}
	for _, values := range records {
		titles[setupCreatedID(tb, s, "items", values)] = values["title"].(string)
	}
	return s, titles
}

func Test_Store_Tiled_Visitor(t *testing.T) {
	near := &schema.Box{XMin: 0, XMax: 10, YMin: 0, YMax: 10}
	cases := []struct {
		name  string
		area  *schema.Box
		pixel float64
		want  []string
	}{
		{name: "the objects of the records the list gives", want: []string{"open", "open"}},
		{name: "a record the condition hides does not merge with those shown", area: near, pixel: 1, want: []string{"open"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, titles := setupVisitorItems(t)
			window := schema.Window{Area: c.area, PixelX: c.pixel, PixelY: c.pixel}

			reads := setupTileReads(t, s, rules.Who{}, titles, "a", window, "")

			assert.ElementsMatch(t, c.want, reads)
		})
	}
}

func Test_Store_Tiled_VisitorExtent(t *testing.T) {
	cases := []struct {
		name    string
		who     rules.Who
		want    int64
		wantBox *schema.Box
	}{
		{name: "the records the list gives", who: rules.Who{}, want: 2,
			wantBox: &schema.Box{XMin: 1, XMax: 50, YMin: 1, YMax: 50}},
		{name: "every record for the administrator", who: rules.Who{Administrator: true}, want: 4,
			wantBox: &schema.Box{XMin: 1, XMax: 90, YMin: 1, YMax: 90}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupVisitorItems(t)
			tiled, err := s.Tiled(context.Background(), "items", "a", c.who, setupBoxParams(t, ""))
			require.NoError(t, err)

			count, box, err := tiled.Extent(context.Background())

			require.NoError(t, err)
			assert.Equal(t, c.want, count)
			assertBox(t, c.wantBox, box)
		})
	}
}

func Test_Store_Tiled_Hidden(t *testing.T) {
	cases := []struct {
		name  string
		table string
		field string
	}{
		{name: "a field the visitor does not see", table: "items", field: "c"},
		{name: "a table the visitor does not see", table: "private", field: "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupVisitorItems(t)

			_, err := s.Tiled(context.Background(), c.table, c.field, rules.Who{}, setupBoxParams(t, ""))

			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}
