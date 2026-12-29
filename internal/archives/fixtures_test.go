package archives

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/s3"
	"github.com/amauryval/amer/internal/sealed"
	"github.com/amauryval/amer/internal/store"
)

const (
	testKey  = "0123456789abcdef0123456789abcdef"
	pinLabel = "keep it"
)

var (
	admin = rules.Who{Administrator: true}
	quiet = slog.New(slog.DiscardHandler)
)

type fakeBucket struct {
	objects map[string][]byte
	fail    map[string]error
	lists   int
}

func setupBucket() *fakeBucket {
	return &fakeBucket{objects: map[string][]byte{}, fail: map[string]error{}}
}

func (b *fakeBucket) Put(_ context.Context, name string, content io.Reader) error {
	if err := b.fail["put"]; err != nil {
		return err
	}
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	b.objects[name] = data
	return nil
}

func (b *fakeBucket) Get(_ context.Context, name string) (io.ReadCloser, error) {
	if err := b.fail["get"]; err != nil {
		return nil, err
	}
	data, ok := b.objects[name]
	if !ok {
		return nil, fmt.Errorf("get %s: %w", name, fs.ErrNotExist)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (b *fakeBucket) List(context.Context) ([]s3.Object, error) {
	b.lists++
	if err := b.fail["list"]; err != nil {
		return nil, err
	}
	var objects []s3.Object
	for name, data := range b.objects {
		objects = append(objects, s3.Object{Name: name, Size: int64(len(data))})
	}
	return objects, nil
}

func (b *fakeBucket) Remove(_ context.Context, name string) error {
	if err := b.fail["remove"]; err != nil {
		return err
	}
	delete(b.objects, name)
	return nil
}

func setupStore(tb testing.TB, dir string, series ...store.Series) *store.Store {
	tb.Helper()
	s, err := store.Open(tb.Context(), store.Options{Dir: dir, Series: series, Logger: quiet})
	require.NoError(tb, err)
	tb.Cleanup(func() { _ = s.Close() })
	return s
}

func setupComponentSeries() store.Series {
	return store.Series{Component: "parts", Files: fstest.MapFS{
		"0001_parts.sql": {Data: []byte("CREATE TABLE parts_list (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version INTEGER NOT NULL)")},
	}}
}

func setupFiles(tb testing.TB, dir string) *files.Dir {
	tb.Helper()
	contents, err := files.Open(dir)
	require.NoError(tb, err)
	tb.Cleanup(func() { _ = contents.Close() })
	return contents
}

func setupArchives(tb testing.TB, dir string, bucket Bucket) *Archives {
	tb.Helper()
	a, err := New(Config{WorkDir: dir, Key: testKey, Bucket: bucket, Logger: quiet})
	require.NoError(tb, err)
	return a
}

func setupSource(s *store.Store, contents *files.Dir) Source {
	return Source{Snapshot: s.Snapshot, Contents: contents}
}

func setupFile(tb testing.TB, s *store.Store, contents *files.Dir, name, text string) string {
	tb.Helper()
	data, err := contents.Keep(strings.NewReader(text), name)
	require.NoError(tb, err)
	_, err = s.CreateFile(tb.Context(), admin, store.NewFile{Name: name, Source: data})
	require.NoError(tb, err)
	return data.Content
}

func setupMade(tb testing.TB, a *Archives, s *store.Store, contents *files.Dir, reason Reason) string {
	tb.Helper()
	name, err := a.Make(tb.Context(), reason, setupSource(s, contents), nil)
	require.NoError(tb, err)
	return name
}

func agoName(days int, reason Reason) string {
	madeAt := time.Now().Add(-time.Duration(days) * 24 * time.Hour).UTC().Truncate(time.Second)
	return Name{MadeAt: madeAt, Reason: reason}.String()
}

func archiveBytes(name string) []byte {
	return []byte("archive " + name)
}

type where struct {
	disk, storage, pinned bool
}

func placeArchive(tb testing.TB, dir string, b *fakeBucket, name string, w where) {
	tb.Helper()
	if w.disk {
		require.NoError(tb, os.WriteFile(filepath.Join(dir, directory, name), archiveBytes(name), 0o600))
		if w.pinned {
			require.NoError(tb, os.WriteFile(filepath.Join(dir, directory, name+pinSuffix), []byte(pinLabel), 0o600))
		}
	}
	if w.storage {
		b.objects[name+sealedSuffix] = sealBytes(tb, testKey, archiveBytes(name))
		if w.pinned {
			b.objects[name+pinSuffix] = []byte(pinLabel)
		}
	}
}

func sealBytes(tb testing.TB, key string, data []byte) []byte {
	tb.Helper()
	reader, err := sealed.Seal(key, bytes.NewReader(data))
	require.NoError(tb, err)
	sealedData, err := io.ReadAll(reader)
	require.NoError(tb, err)
	return sealedData
}

func openBytes(tb testing.TB, key string, data []byte) []byte {
	tb.Helper()
	reader, err := sealed.Open(key, bytes.NewReader(data))
	require.NoError(tb, err)
	clear, err := io.ReadAll(reader)
	require.NoError(tb, err)
	return clear
}

type entry struct {
	name   string
	method uint16
	data   []byte
}

func readEntries(tb testing.TB, path string) []entry {
	tb.Helper()
	reader, err := zip.OpenReader(path)
	require.NoError(tb, err)
	defer func() { assert.NoError(tb, reader.Close()) }()
	var entries []entry
	for _, file := range reader.File {
		content, err := file.Open()
		require.NoError(tb, err)
		data, err := io.ReadAll(content)
		require.NoError(tb, err)
		require.NoError(tb, content.Close())
		entries = append(entries, entry{name: file.Name, method: file.Method, data: data})
	}
	return entries
}

func writeEntries(tb testing.TB, path string, entries []entry) {
	tb.Helper()
	file, err := os.Create(path)
	require.NoError(tb, err)
	writer := zip.NewWriter(file)
	for _, e := range entries {
		entryWriter, err := writer.CreateHeader(&zip.FileHeader{Name: e.name, Method: e.method})
		require.NoError(tb, err)
		_, err = entryWriter.Write(e.data)
		require.NoError(tb, err)
	}
	require.NoError(tb, writer.Close())
	require.NoError(tb, file.Close())
}

func rewrite(tb testing.TB, src string, change func([]entry) []entry) string {
	tb.Helper()
	dst := filepath.Join(tb.TempDir(), "tampered.zip")
	writeEntries(tb, dst, change(readEntries(tb, src)))
	return dst
}

func indexOf(tb testing.TB, entries []entry, name string) int {
	tb.Helper()
	for i, e := range entries {
		if e.name == name {
			return i
		}
	}
	require.Failf(tb, "no entry", "%q", name)
	return -1
}

func editManifest(tb testing.TB, entries []entry, edit func(map[string]any)) []entry {
	tb.Helper()
	i := indexOf(tb, entries, manifestEntry)
	var manifest map[string]any
	require.NoError(tb, json.Unmarshal(entries[i].data, &manifest))
	edit(manifest)
	data, err := json.Marshal(manifest)
	require.NoError(tb, err)
	entries[i].data = data
	return entries
}

func replaceDatabase(tb testing.TB, entries []entry, data []byte) []entry {
	tb.Helper()
	entries[indexOf(tb, entries, databaseEntry)].data = data
	digest := sha256.Sum256(data)
	return editManifest(tb, entries, func(m map[string]any) {
		m["database_bytes"] = len(data)
		m["database_digest"] = hex.EncodeToString(digest[:])
	})
}

func archivesOf(tb testing.TB, dir string) []string {
	tb.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, directory))
	require.NoError(tb, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
