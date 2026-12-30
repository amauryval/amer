package datafile

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

type readingCase struct {
	name string
	call func(context.Context, *Reader, Source) error
}

var readingCases = []readingCase{
	{name: "columns", call: func(ctx context.Context, r *Reader, src Source) error {
		_, err := r.Columns(ctx, src, nil)
		return err
	}},
	{name: "rows", call: func(ctx context.Context, r *Reader, src Source) error {
		_, err := r.Rows(ctx, src, nil)
		return err
	}},
	{name: "tiles", call: func(ctx context.Context, r *Reader, src Source) error {
		_, err := r.Tiled(ctx, src, "n", nil)
		return err
	}},
	{name: "row", call: func(ctx context.Context, r *Reader, src Source) error {
		_, err := r.Row(ctx, src, 1)
		return err
	}},
}

func utf16LE(text string) []byte {
	out := []byte{0xFF, 0xFE}
	for _, unit := range utf16.Encode([]rune(text)) {
		out = binary.LittleEndian.AppendUint16(out, unit)
	}
	return out
}

func Test_Reader_Format(t *testing.T) {
	cases := []struct {
		name string
		mime string
	}{
		{name: "another type", mime: "image/png"},
		{name: "link", mime: ""},
	}
	for _, c := range cases {
		for _, reading := range readingCases {
			t.Run(c.name+" "+reading.name, func(t *testing.T) {
				contents := setupContents(t)
				src := setupCSV(t, contents, "n\n1\n")
				src.Type = c.mime
				failure := failureOf(t, reading.call(t.Context(), setupReader(t, contents), src))
				assert.Equal(t, CodeUnreadable, failure.Code)
				assert.Equal(t, "format", failure.Params["reason"])
			})
		}
	}
}

func Test_Reader_Content(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		content []byte
	}{
		{name: "truncated parquet", file: "broken.parquet", content: []byte("PAR1 not a parquet PAR1")},
		{name: "UTF-16 CSV", file: "utf16.csv", content: utf16LE("a;b\n1;2\n")},
	}
	for _, c := range cases {
		for _, reading := range readingCases {
			t.Run(c.name+" "+reading.name, func(t *testing.T) {
				contents := setupContents(t)
				src := setupFile(t, contents, c.file, c.content)
				failure := failureOf(t, reading.call(t.Context(), setupReader(t, contents), src))
				assert.Equal(t, CodeUnreadable, failure.Code)
				assert.Equal(t, "content", failure.Params["reason"])
			})
		}
	}
}

func Test_Reader_Removed(t *testing.T) {
	for _, reading := range readingCases {
		t.Run(reading.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, "n\n1\n")
			require.NoError(t, contents.Remove(src.Content))
			err := reading.call(t.Context(), setupReader(t, contents), src)
			assert.ErrorIs(t, err, fs.ErrNotExist)
		})
	}
}

func Test_Reader_Canceled(t *testing.T) {
	for _, reading := range readingCases {
		t.Run(reading.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, "n\n1\n")
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			err := reading.call(ctx, setupReader(t, contents), src)
			assert.ErrorIs(t, err, context.Canceled)
		})
	}
}

func Test_Reader_Closed(t *testing.T) {
	for _, reading := range readingCases {
		t.Run(reading.name, func(t *testing.T) {
			contents := setupContents(t)
			src := setupCSV(t, contents, "n\n1\n")
			r := New(setupDuckDir(), contents, setupRoom, setupLogger())
			require.NoError(t, r.Close())
			err := reading.call(t.Context(), r, src)
			assert.ErrorIs(t, err, ErrUnavailable)
		})
	}
}

func Test_Reader_TextNotOpened(t *testing.T) {
	contents := setupContents(t)
	src := setupCSV(t, contents,
		"v\n/etc/passwd\nhttps://example.com/data.csv\n'; DROP TABLE items; --\nread_csv('/etc/passwd')\n")
	page := setupPage(t, setupReader(t, contents), src, nil)
	assert.Equal(t, []any{
		"/etc/passwd",
		"https://example.com/data.csv",
		"'; DROP TABLE items; --",
		"read_csv('/etc/passwd')",
	}, servedOf(page, "v"))
}

func Test_Reader_CacheRemade(t *testing.T) {
	contents := setupContents(t)
	src := setupFile(t, contents, "data.csv", []byte("v\ncaf\xe9\n"))
	r := setupReader(t, contents)
	assert.Equal(t, []any{"café"}, servedOf(setupPage(t, r, src, nil), "v"))
	entries, err := os.ReadDir(contents.Cache())
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	for _, entry := range entries {
		require.NoError(t, os.RemoveAll(filepath.Join(contents.Cache(), entry.Name())))
	}
	assert.Equal(t, []any{"café"}, servedOf(setupPage(t, r, src, nil), "v"))
}

func Test_Reader_GeoParquet(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents,
		"SELECT 1 AS id, ST_Point(2.35, 48.85) AS geom UNION ALL SELECT 2, ST_Point(5, 40) "+
			"UNION ALL SELECT 3, ST_Point(3, 49)")
	t.Run("columns", func(t *testing.T) {
		table := setupTable(t, r, src, nil)
		require.Len(t, table.Columns, 2)
		assert.Equal(t, schema.Geometry, table.Columns[1].Found)
		assert.Equal(t, json.RawMessage("4326"), table.Columns[1].SRID)
		assert.Equal(t, int64(3), table.Rows)
	})
	t.Run("geometry as GeoJSON", func(t *testing.T) {
		page := setupPage(t, r, src, nil)
		raw, ok := page.Items[0]["geom"].(json.RawMessage)
		require.True(t, ok)
		assert.JSONEq(t, `{"type":"Point","coordinates":[2.35,48.85]}`, string(raw))
	})
	t.Run("bbox keeps what it touches", func(t *testing.T) {
		page := setupPage(t, r, src, url.Values{"filter[geom][bbox]": {"2,48,3,49"}})
		assert.Equal(t, []any{int64(1), int64(3)}, servedOf(page, "id"))
	})
}
