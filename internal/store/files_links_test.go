package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

type writtenRecorder struct{ written map[string]bool }

func (r *writtenRecorder) Written(tables map[string]bool) { r.written = tables }

func (r *writtenRecorder) Changed([]string) {}

func Test_Store_CreateLink(t *testing.T) {
	s := setupFilesStore(t)

	record, err := s.CreateFile(context.Background(), admin, setupNewLink("a.html", false))

	require.NoError(t, err)
	assert.Equal(t, "a.html", record[schema.FileName])
	assert.Equal(t, "https://a.test/a.html", record[schema.FileURL])
	assert.Equal(t, linkPage, record[schema.FileType])
	for _, column := range []string{schema.FileSize, schema.FileDigest, schema.FileWidth, schema.FileHeight} {
		assert.Nil(t, record[column])
	}
	assert.NotContains(t, record, schema.FileContent)
}

func Test_Store_FileContents_link(t *testing.T) {
	s := setupFilesStore(t)
	setupFile(t, s, admin, false)
	setupSent(t, s, admin, setupNewLink("a.html", false))

	contents, err := s.FileContents(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{"content-a.png"}, contents)
}

func Test_Store_Apply_linkProblems(t *testing.T) {
	cases := []struct {
		name      string
		table     string
		field     string
		mediaType string
		want      []schema.Problem
	}{
		{name: "a link in a field without accept", table: "items", field: "secret", mediaType: linkPage,
			want: []schema.Problem{{Path: "secret", Code: schema.CodeAccept}}},
		{name: "a link in a field taking any type", table: "clips", field: "any", mediaType: linkPage},
		{name: "a link in a field taking its type", table: "clips", field: "video", mediaType: linkVideo},
		{name: "a link of another type than the field takes", table: "clips", field: "video", mediaType: linkPage,
			want: []schema.Problem{{Path: "video", Code: schema.CodeAccept, Params: map[string]any{"accept": []string{linkVideo}}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			item := setupApplied(t, s, Write{Op: Create, Table: c.table, Values: Record{"title": "a"}})[0][columnID].(string)
			file := setupSent(t, s, admin, NewFile{Name: "a.html", Source: Link{URL: "https://a.test/a.html", Type: c.mediaType}})

			_, err := s.Apply(context.Background(), admin, []Write{{Op: Update, Table: c.table, ID: item, Version: 1,
				Values: Record{c.field: file}}})

			var invalid *InvalidError
			if errors.As(err, &invalid) {
				assert.ElementsMatch(t, c.want, invalid.Problems)
				return
			}
			require.NoError(t, err)
			assert.Nil(t, c.want)
		})
	}
}

func Test_Store_Apply_linkList(t *testing.T) {
	s := setupFilesStore(t)
	content := setupFile(t, s, admin, false)
	page := setupSent(t, s, admin, setupNewLink("a.html", false))
	video := setupSent(t, s, admin, NewFile{Name: "b.mp4", Source: Link{URL: "https://youtu.be/dQw4w9WgXcQ", Type: linkVideo}})

	item := setupApplied(t, s, Write{Op: Create, Table: "clips", Values: Record{"title": "a",
		"gallery": []string{content, page, video}, "links": []string{page, video}}})[0][columnID].(string)

	assert.Equal(t, []string{content, page, video}, setupGet(t, s, "clips", item)["gallery"])
	assert.Equal(t, []string{page, video}, setupGet(t, s, "clips", item)["links"])
}

func Test_Store_UpdateLink(t *testing.T) {
	readOnly := []schema.Problem{{Path: schema.FileURL, Code: schema.CodeReadOnly}}
	cases := []struct {
		name     string
		file     NewFile
		holds    []string
		edit     FileEdit
		wantType string
		want     []schema.Problem
	}{
		{name: "a new address told as a video, taken by the holders", file: setupNewLink("a.html", false),
			holds: []string{"open any"}, edit: FileEdit{Source: Link{URL: "https://youtu.be/dQw4w9WgXcQ", Type: linkVideo}},
			wantType: linkVideo},
		{name: "a new type refused by a holder", file: NewFile{Name: "b.mp4", Source: Link{URL: "https://youtu.be/dQw4w9WgXcQ", Type: linkVideo}},
			holds: []string{"video"}, edit: FileEdit{Source: Link{URL: "https://a.test/a.html", Type: linkPage}},
			want: []schema.Problem{{Path: schema.FileType, Code: schema.CodeAccept, Params: map[string]any{"accept": []string{linkVideo}}}}},
		{name: "a content given to a link", file: setupNewLink("a.html", false),
			edit: FileEdit{Source: FileData{Content: "c", Type: "image/png", Digest: "d", Size: 1}}, want: readOnly},
		{name: "a url given to a content", file: setupNewFile("a.png", false),
			edit: FileEdit{Source: Link{URL: "https://a.test/a.html", Type: linkPage}}, want: readOnly},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			id := setupSent(t, s, admin, c.file)
			for _, holder := range c.holds {
				setupHeld(t, s, holder, id)
			}

			updated, err := s.UpdateFile(context.Background(), admin, id, 0, c.edit)

			if c.want != nil {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				assert.Equal(t, c.want, invalid.Problems)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantType, updated[schema.FileType])
		})
	}
}

func Test_Store_UpdateLink_signal(t *testing.T) {
	recorder := &writtenRecorder{}
	opts := setupFilesOptions(t)
	opts.Listener = recorder
	s := setupStore(t, opts)
	id := setupSent(t, s, admin, setupNewLink("a.html", false))
	setupHeld(t, s, "open any", id)

	_, err := s.UpdateFile(context.Background(), admin, id, 0, FileEdit{Source: Link{URL: "https://youtu.be/dQw4w9WgXcQ", Type: linkVideo}})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"clips": true}, recorder.written)
}

func Test_Store_SweepLink(t *testing.T) {
	s := setupFilesStore(t)
	id := setupSent(t, s, admin, setupNewLink("a.html", false))
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	sweep := func(now time.Time) {
		require.NoError(t, s.SweepFiles(context.Background(), now, now.Add(-24*time.Hour)))
	}

	sweep(at)
	sweep(at.Add(23 * time.Hour))
	assert.True(t, setupFileIDs(t, s)[id])

	sweep(at.Add(25 * time.Hour))
	assert.False(t, setupFileIDs(t, s)[id])
}
