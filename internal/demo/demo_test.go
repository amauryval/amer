package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"path"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

var (
	errDiagram = errors.New("the diagram refused")
	wantCounts = map[string]int{genres: 12, authors: 40, libraries: 8, books: 150, readers: 60, loans: 300}
	demoDays   = []struct {
		name string
		now  time.Time
	}{
		{name: "29 February", now: time.Date(2028, time.February, 29, 12, 0, 0, 0, time.UTC)},
		{name: "1 January", now: time.Date(2027, time.January, 1, 12, 0, 0, 0, time.UTC)},
		{name: "a summer day", now: time.Date(2026, time.July, 14, 12, 0, 0, 0, time.UTC)},
	}
)

type fakeContents struct{}

func (fakeContents) Keep(_ io.Reader, name string) (store.FileData, error) {
	kinds := map[string]string{".png": "image/png", ".txt": "text/plain", ".pdf": "application/pdf"}
	return store.FileData{Content: name, Type: kinds[path.Ext(name)], Digest: name, Size: 1, Width: 160, Height: 240}, nil
}

type failingDiagram struct{ Store }

func (failingDiagram) WriteDiagram(context.Context, map[string]store.Place) (map[string]store.Place, error) {
	return nil, errDiagram
}

func setupStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), store.Options{Dir: t.TempDir(), Logger: slog.New(slog.DiscardHandler)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func setupLoaded(t *testing.T, now time.Time) *store.Store {
	t.Helper()
	s := setupStore(t)
	_, err := Load(t.Context(), Target{Store: s, Contents: fakeContents{}}, now)
	require.NoError(t, err)
	return s
}

func setupDescribe(t *testing.T, s *store.Store) store.Description {
	t.Helper()
	description, err := s.Describe(t.Context())
	require.NoError(t, err)
	return description
}

func setupTable(t *testing.T, s *store.Store, name string) {
	t.Helper()
	_, err := s.Change(t.Context(), store.SchemaChange{
		Change: schema.Change{
			Table: name,
			Put:   &schema.Definition{API: true, Fields: []schema.FieldDefinition{field("title", schema.Text)}},
		},
		Version: setupDescribe(t, s).Version,
	})
	require.NoError(t, err)
}

func setupList(t *testing.T, s *store.Store, table string, who rules.Who) []store.Record {
	t.Helper()
	var items []store.Record
	params := url.Values{}
	for {
		page, err := s.List(t.Context(), table, who, params)
		require.NoError(t, err)
		items = append(items, page.Items...)
		if page.Next == nil {
			return items
		}
		params.Set(rules.ParamCursor, *page.Next)
	}
}

func setupTables(t *testing.T, s *store.Store) map[string][]store.Record {
	t.Helper()
	tables := map[string][]store.Record{}
	for name, count := range wantCounts {
		items := setupList(t, s, name, administrator())
		require.Len(t, items, count, name)
		tables[name] = items
	}
	return tables
}

func setupTitles(t *testing.T, s *store.Store) []string {
	t.Helper()
	var titles []string
	for _, item := range setupTables(t, s)[books] {
		titles = append(titles, item["titre"].(string))
	}
	slices.Sort(titles)
	return titles
}

func setupGeometry(t *testing.T, value any) map[string]any {
	t.Helper()
	raw, ok := value.(json.RawMessage)
	require.True(t, ok, "%v is no geometry", value)
	var geometry map[string]any
	require.NoError(t, json.Unmarshal(raw, &geometry))
	return geometry
}

func startOf(coordinates any) any {
	if list, ok := coordinates.([]any); ok {
		if _, nested := list[0].([]any); nested {
			return startOf(list[0])
		}
	}
	return coordinates
}

// referenced lists the ids a relation value points to.
func referenced(value any) []string {
	switch v := value.(type) {
	case nil:
		return nil
	case []string:
		return v
	case []any:
		ids := make([]string, 0, len(v))
		for _, item := range v {
			ids = append(ids, fmt.Sprint(item))
		}
		return ids
	default:
		return []string{fmt.Sprint(v)}
	}
}

func cardHeight(t table) int {
	return headerHeight + (len(t.definition.Fields)+1)*rowHeight
}

func overlaps(a, b store.Place, heightA, heightB int) bool {
	return a.X < b.X+cardWidth && b.X < a.X+cardWidth && a.Y < b.Y+heightB && b.Y < a.Y+heightA
}

func Test_Load(t *testing.T) {
	s := setupStore(t)

	names, err := Load(t.Context(), Target{Store: s, Contents: fakeContents{}}, demoDays[0].now)

	require.NoError(t, err)
	assert.Equal(t, []string{genres, authors, libraries, books, readers, loans}, names)
	counts := map[string]int{}
	for name, table := range setupDescribe(t, s).Tables {
		counts[name] = table.Records
	}
	assert.Equal(t, wantCounts, counts)
}

func Test_Load_titles(t *testing.T) {
	first := setupTitles(t, setupLoaded(t, demoDays[0].now))
	second := setupTitles(t, setupLoaded(t, demoDays[0].now))

	assert.NotEmpty(t, first)
	assert.Equal(t, first, second)
}

func Test_Load_relations(t *testing.T) {
	tables := setupTables(t, setupLoaded(t, demoDays[0].now))
	ids := map[string]map[string]bool{}
	for name, items := range tables {
		ids[name] = map[string]bool{}
		for _, item := range items {
			ids[name][item[schema.ColumnID].(string)] = true
		}
	}
	for _, def := range definitions() {
		for _, f := range def.definition.Fields {
			if f.Type != schema.Relation && f.Type != schema.Relations {
				continue
			}
			checked := 0
			for _, item := range tables[def.name] {
				for _, id := range referenced(item[f.Name]) {
					assert.True(t, ids[f.Table][id], "%s.%s points to no record of %s", def.name, f.Name, f.Table)
					checked++
				}
			}
			assert.NotZero(t, checked, "%s.%s", def.name, f.Name)
		}
	}
}

func Test_Load_libraries(t *testing.T) {
	items := setupTables(t, setupLoaded(t, demoDays[0].now))[libraries]
	holes, parts, absent, planned := 0, 0, 0, 0
	for _, item := range items {
		location := setupGeometry(t, item["emplacement"])
		assert.Equal(t, "Point", location["type"], item["nom"])
		area := setupGeometry(t, item["secteur"])
		assert.Contains(t, []any{"Polygon", "MultiPolygon"}, area["type"], item["nom"])
		count := len(area["coordinates"].([]any))
		if area["type"] == "Polygon" && count == 2 {
			holes++
		}
		if area["type"] == "MultiPolygon" && count == 2 {
			parts++
		}
		if item["tournee"] == nil {
			absent++
		} else {
			line := setupGeometry(t, item["tournee"])
			assert.Contains(t, []any{"LineString", "MultiLineString"}, line["type"], item["nom"])
			assert.Equal(t, location["coordinates"], startOf(line["coordinates"]), item["nom"])
		}
		if item["plan"] != nil {
			assert.Equal(t, "GeometryCollection", setupGeometry(t, item["plan"])["type"], item["nom"])
			planned++
		}
	}
	assert.Equal(t, 1, holes, "polygons of two rings")
	assert.Equal(t, 1, parts, "multipolygons of two parts")
	assert.Equal(t, 2, absent, "libraries without tournee")
	assert.Equal(t, 2, planned, "libraries with plan")
}

func Test_Load_bookLibraries(t *testing.T) {
	unnamed := 0
	for _, item := range setupTables(t, setupLoaded(t, demoDays[0].now))[books] {
		if item["bibliotheque"] == nil {
			unnamed++
		}
	}
	assert.Equal(t, 15, unnamed)
}

func Test_Load_loans(t *testing.T) {
	for _, day := range demoDays {
		t.Run(day.name, func(t *testing.T) {
			today := day.now.Format(time.DateOnly)
			for _, item := range setupTables(t, setupLoaded(t, day.now))[loans] {
				since, due := item["emprunte_le"].(string), item["a_rendre_le"].(string)
				if returned, _ := item["rendu_le"].(string); returned != "" {
					assert.Equal(t, statusReturned, item["statut"])
					assert.GreaterOrEqual(t, returned, since)
					assert.LessOrEqual(t, returned, today)
					continue
				}
				want := statusOpen
				if due < today {
					want = statusLate
				}
				assert.Equal(t, want, item["statut"])
			}
		})
	}
}

func Test_Load_visitor(t *testing.T) {
	cases := []struct {
		name    string
		table   string
		wantErr error
	}{
		{name: "books with a visible flag", table: books},
		{name: "readers are not found", table: readers, wantErr: store.ErrNotFound},
		{name: "loans are not found", table: loans, wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupLoaded(t, demoDays[0].now)

			page, err := s.List(t.Context(), c.table, rules.Who{}, url.Values{})

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, page.Items)
			for _, item := range page.Items {
				assert.Equal(t, true, item["visible"])
				assert.NotContains(t, item, "note_interne")
			}
		})
	}
}

func Test_Load_libraries_visitor(t *testing.T) {
	items := setupList(t, setupLoaded(t, demoDays[0].now), libraries, rules.Who{})

	require.Len(t, items, wantCounts[libraries])
	for _, item := range items {
		assert.IsType(t, json.RawMessage{}, item["emplacement"], item["nom"])
		assert.IsType(t, json.RawMessage{}, item["secteur"], item["nom"])
	}
}

func Test_Load_refused(t *testing.T) {
	s := setupStore(t)
	setupTable(t, s, "items")
	before := setupDescribe(t, s)

	_, err := Load(t.Context(), Target{Store: s, Contents: fakeContents{}}, demoDays[0].now)

	assert.ErrorIs(t, err, ErrNotEmpty)
	assert.Equal(t, before, setupDescribe(t, s))
}

func Test_Load_failure(t *testing.T) {
	s := setupStore(t)

	_, err := Load(t.Context(), Target{Store: failingDiagram{s}, Contents: fakeContents{}}, demoDays[0].now)

	assert.ErrorIs(t, err, errDiagram)
	assert.Empty(t, setupDescribe(t, s).Tables)
	contents, err := s.FileContents(t.Context())
	require.NoError(t, err)
	assert.Empty(t, contents)
}

func Test_places(t *testing.T) {
	tables := definitions()
	placed := places(tables)

	require.Len(t, placed, len(tables))
	for i, a := range tables {
		require.Contains(t, placed, a.name)
		for _, b := range tables[i+1:] {
			assert.False(t, overlaps(placed[a.name], placed[b.name], cardHeight(a), cardHeight(b)),
				"%s overlaps %s", a.name, b.name)
		}
	}
}
