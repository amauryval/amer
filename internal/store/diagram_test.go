package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupWriteDiagram(t *testing.T, s *Store, places map[string]Place) map[string]Place {
	t.Helper()
	kept, err := s.WriteDiagram(t.Context(), places)
	require.NoError(t, err)
	return kept
}

func setupReadDiagram(t *testing.T, s *Store) map[string]Place {
	t.Helper()
	kept, err := s.ReadDiagram(t.Context())
	require.NoError(t, err)
	return kept
}

func Test_ReadDiagram(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	kept := setupReadDiagram(t, s)
	assert.NotNil(t, kept)
	assert.Empty(t, kept)
}

func Test_WriteDiagram(t *testing.T) {
	cases := []struct {
		name   string
		before map[string]Place
		places map[string]Place
		want   map[string]Place
	}{
		{name: "two places written and read back",
			places: map[string]Place{"items": {X: 1, Y: 2}, "parents": {X: 3, Y: 4}},
			want:   map[string]Place{"items": {X: 1, Y: 2}, "parents": {X: 3, Y: 4}}},
		{name: "a write replaces all the places",
			before: map[string]Place{"items": {X: 1, Y: 2}, "parents": {X: 3, Y: 4}},
			places: map[string]Place{"items": {X: 5, Y: 6}},
			want:   map[string]Place{"items": {X: 5, Y: 6}}},
		{name: "an empty write empties the diagram",
			before: map[string]Place{"items": {X: 1, Y: 2}},
			places: map[string]Place{},
			want:   map[string]Place{}},
		{name: "an unknown table is left out",
			places: map[string]Place{"missing": {X: 1, Y: 1}, "items": {X: 2, Y: 2}},
			want:   map[string]Place{"items": {X: 2, Y: 2}}},
		{name: "the files table is left out",
			places: map[string]Place{"_files": {X: 1, Y: 1}},
			want:   map[string]Place{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
			setupWriteDiagram(t, s, c.before)
			kept := setupWriteDiagram(t, s, c.places)
			assert.Equal(t, c.want, kept)
			assert.Equal(t, c.want, setupReadDiagram(t, s))
		})
	}
}

func Test_Diagram_DroppedTable(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	setupApply(t, s, "things", fieldTitle)
	setupWriteDiagram(t, s, map[string]Place{"things": {X: 1, Y: 1}, "items": {X: 2, Y: 2}})
	setupChanged(t, s, setupDrop(setupVersion(t, s), "things"))

	assert.Equal(t, map[string]Place{"items": {X: 2, Y: 2}}, setupReadDiagram(t, s))

	kept := setupWriteDiagram(t, s, map[string]Place{"things": {X: 3, Y: 3}, "items": {X: 2, Y: 2}})
	assert.Equal(t, map[string]Place{"items": {X: 2, Y: 2}}, kept)
	assert.Equal(t, map[string]Place{"items": {X: 2, Y: 2}}, setupReadDiagram(t, s))
}

func Test_Store_Change_DiagramDroppedThenCreated(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	setupApply(t, s, "things", fieldTitle)
	setupWriteDiagram(t, s, map[string]Place{"things": {X: 1, Y: 1}, "items": {X: 2, Y: 2}})
	setupChanged(t, s, setupDrop(setupVersion(t, s), "things"))
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "things", `{"fields":[`+fieldTitle+`]}`))
	assert.Equal(t, map[string]Place{"items": {X: 2, Y: 2}}, setupReadDiagram(t, s))
}

func Test_Store_Change_DiagramRename(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	setupApply(t, s, "a", fieldTitle)
	setupWriteDiagram(t, s, map[string]Place{"items": {X: 2, Y: 3}, "a": {X: 4, Y: 5}})
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "things", `{"fields":[`+fieldTitle+`],"was":"items"}`))
	assert.Equal(t, map[string]Place{"things": {X: 2, Y: 3}, "a": {X: 4, Y: 5}}, setupReadDiagram(t, s))
}

func Test_Store_Change_DiagramRenameOverLeftover(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	setupApply(t, s, "things", fieldTitle)
	setupWriteDiagram(t, s, map[string]Place{"things": {X: 9, Y: 9}, "items": {X: 2, Y: 3}})
	setupChanged(t, s, setupDrop(setupVersion(t, s), "things"))
	setupChanged(t, s, setupPutJSON(t, setupVersion(t, s), "things", `{"fields":[`+fieldTitle+`],"was":"items"}`))
	assert.Equal(t, map[string]Place{"things": {X: 2, Y: 3}}, setupReadDiagram(t, s))
}

func Test_WriteDiagram_KeepsSchema(t *testing.T) {
	opts := setupOptions(t.TempDir(), setupItemsSeries())
	spy := &listenerSpy{}
	opts.Listener = spy
	s := setupStore(t, opts)
	version := setupVersion(t, s)
	setupWriteDiagram(t, s, map[string]Place{"items": {X: 1, Y: 1}})
	assert.Equal(t, version, setupVersion(t, s))
	assert.Empty(t, spy.calls)
}
