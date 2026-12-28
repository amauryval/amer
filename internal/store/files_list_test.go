package store

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFileNames(tb testing.TB, s *Store) map[string]string {
	tb.Helper()
	ids := map[string]string{}
	for _, name := range []string{"b.png", "a.png", "c.png"} {
		record, err := s.CreateFile(context.Background(), admin, setupNewFile(name, false))
		require.NoError(tb, err)
		ids[name] = record[columnID].(string)
	}
	return ids
}

func setupListedNames(tb testing.TB, page Page) []string {
	tb.Helper()
	names := []string{}
	for _, item := range page.Items {
		names = append(names, item["name"].(string))
	}
	return names
}

func Test_Store_ListFiles(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{name: "sorted by name", query: "sort=name", want: []string{"a.png", "b.png", "c.png"}},
		{name: "sorted down", query: "sort=-name", want: []string{"c.png", "b.png", "a.png"}},
		{name: "filtered by name", query: "sort=name&filter[name]=b.png", want: []string{"b.png"}},
		{name: "filtered by a part of the name", query: "sort=name&filter[name][contains]=B.P", want: []string{"b.png"}},
		{name: "a part in capitals of every name", query: "sort=name&filter[name][contains]=.PNG", want: []string{"a.png", "b.png", "c.png"}},
		{name: "a part of no name", query: "sort=name&filter[name][contains]=x", want: []string{}},
		{name: "limited", query: "sort=name&limit=2", want: []string{"a.png", "b.png"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			setupFileNames(t, s)

			page, err := s.ListFiles(context.Background(), setupQuery(t, c.query, nil))

			require.NoError(t, err)
			assert.Equal(t, c.want, setupListedNames(t, page))
		})
	}
}

func Test_Store_ListFiles_cursor(t *testing.T) {
	s := setupFilesStore(t)
	setupFileNames(t, s)
	first, err := s.ListFiles(context.Background(), setupQuery(t, "sort=name&limit=2", nil))
	require.NoError(t, err)
	require.NotNil(t, first.Next)

	second, err := s.ListFiles(context.Background(), url.Values{"sort": {"name"}, "limit": {"2"}, "cursor": {*first.Next}})

	require.NoError(t, err)
	assert.Equal(t, []string{"c.png"}, setupListedNames(t, second))
	assert.Nil(t, second.Next)
}

func setupFileIDs(tb testing.TB, s *Store) map[string]bool {
	tb.Helper()
	return setupIDs(tb, s, "SELECT id FROM _files")
}

func Test_Store_SweepFiles(t *testing.T) {
	s := setupFilesStore(t)
	id := setupFile(t, s, admin, false)
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	sweep := func(now time.Time) {
		require.NoError(t, s.SweepFiles(context.Background(), now, now.Add(-24*time.Hour)))
	}
	version := setupCount(t, s, "SELECT _version FROM _files WHERE id = '"+id+"'")

	sweep(at)
	sweep(at.Add(23 * time.Hour))
	assert.True(t, setupFileIDs(t, s)[id])
	assert.Equal(t, version, setupCount(t, s, "SELECT _version FROM _files WHERE id = '"+id+"'"))

	sweep(at.Add(25 * time.Hour))
	assert.False(t, setupFileIDs(t, s)[id])
}

func Test_Store_SweepFiles_held(t *testing.T) {
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	sweep := func(s *Store, now time.Time) {
		require.NoError(t, s.SweepFiles(context.Background(), now, now.Add(-24*time.Hour)))
	}
	t.Run("a held file is never removed", func(t *testing.T) {
		s := setupFilesStore(t)
		id := setupFile(t, s, admin, false)
		setupHeld(t, s, "open secret", id)

		sweep(s, at)
		sweep(s, at.Add(25*time.Hour))
		sweep(s, at.Add(50*time.Hour))

		assert.True(t, setupFileIDs(t, s)[id])
	})
	t.Run("a file released starts its clock again", func(t *testing.T) {
		s := setupFilesStore(t)
		id := setupFile(t, s, admin, false)
		sweep(s, at)
		holder := setupHeld(t, s, "open secret", id)
		sweep(s, at.Add(12*time.Hour))
		setupApplied(t, s, Write{Op: Delete, Table: "items", ID: holder, Version: 1})

		sweep(s, at.Add(13*time.Hour))
		sweep(s, at.Add(25*time.Hour))
		assert.True(t, setupFileIDs(t, s)[id])

		sweep(s, at.Add(38*time.Hour))
		assert.False(t, setupFileIDs(t, s)[id])
	})
}
