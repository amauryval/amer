package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

var archiveMadeAt = time.Date(2026, time.January, 10, 8, 0, 0, 0, time.UTC)

type fakeArchives struct {
	listing    archives.Listing
	download   archives.Download
	err        error
	restoreErr error
	calls      int
	name       string
	label      string
}

func (f *fakeArchives) note(name string) error {
	f.calls++
	f.name = name
	return f.err
}

func (f *fakeArchives) List(context.Context) (archives.Listing, error) {
	f.calls++
	return f.listing, f.err
}

func (f *fakeArchives) Exists(_ context.Context, name string) error {
	return f.note(name)
}

func (f *fakeArchives) Content(_ context.Context, name string) (archives.Download, error) {
	return f.download, f.note(name)
}

func (f *fakeArchives) Pin(_ context.Context, name, label string) error {
	f.label = label
	return f.note(name)
}

func (f *fakeArchives) Unpin(_ context.Context, name string) error {
	return f.note(name)
}

func (f *fakeArchives) Remove(_ context.Context, name string) error {
	return f.note(name)
}

func (f *fakeArchives) AskRestore(name string) error {
	f.calls++
	f.name = name
	return f.restoreErr
}

type failingStream struct{ sent bool }

func (f *failingStream) Read(p []byte) (int, error) {
	if f.sent {
		return 0, errors.New("the storage broke")
	}
	f.sent = true
	return copy(p, "part"), nil
}

func (f *failingStream) Close() error { return nil }

func setupArchiveFile(t *testing.T, content string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.zip")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	file, err := os.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })
	return file
}

func Test_server_listArchives(t *testing.T) {
	cases := []struct {
		name     string
		listing  archives.Listing
		states   []jobs.State
		wantJSON string
	}{
		{name: "no archive, no storage", wantJSON: `{"archives":[],"storage":false,"storage_error":false,"next_at":null}`},
		{
			name: "a night archive on the disk and the storage, pinned, the next one due",
			listing: archives.Listing{Storage: true, Archives: []archives.Info{{Name: "a", MadeAt: archiveMadeAt,
				Reason: "night", Bytes: 12, Pinned: true, Label: "kept", OnDisk: true, OnStorage: true}}},
			states: []jobs.State{{Name: jobs.ArchiveJob, Daily: "03:00", Next: jobsDaily}},
			wantJSON: `{"archives":[{"name":"a","made_at":"2026-01-10T08:00:00.000Z","reason":"night","bytes":12,` +
				`"pinned":true,"label":"kept","on_disk":true,"on_storage":true}],"storage":true,"storage_error":false,` +
				`"next_at":"2026-01-11T03:00:00.000Z"}`,
		},
		{
			name:     "the storage cannot be read, none of the disk listed",
			listing:  archives.Listing{Storage: true, StorageError: true},
			wantJSON: `{"archives":[],"storage":true,"storage_error":true,"next_at":null}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{states: c.states}, Archives: &fakeArchives{listing: c.listing}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/archives", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, c.wantJSON, rec.Body.String())
		})
	}
}

func Test_server_askArchive(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "asked", wantStatus: http.StatusNoContent},
		{name: "a run under way", err: jobs.ErrRunning, wantStatus: http.StatusConflict, wantBody: `{"code":"running"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeJobs{err: c.err}
			handler, _ := setupAPI(t, Config{Jobs: fake, Archives: &fakeArchives{}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/archives", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, jobs.ArchiveJob, fake.started)
			assert.Equal(t, store.StartedByAdministrator, fake.startedBy)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_archiveContent(t *testing.T) {
	cases := []struct {
		name       string
		file       string
		stream     string
		err        error
		headers    map[string]string
		wantStatus int
		wantBody   string
		wantCode   string
	}{
		{name: "on the disk", file: "zip-bytes", wantStatus: http.StatusOK, wantBody: "zip-bytes"},
		{name: "on the disk, a range", file: "zip-bytes", headers: map[string]string{"Range": "bytes=0-2"},
			wantStatus: http.StatusPartialContent, wantBody: "zip"},
		{name: "from the storage", stream: "stream-bytes", wantStatus: http.StatusOK, wantBody: "stream-bytes"},
		{name: "unknown name", err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantCode: "not_found"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			download := archives.Download{Name: "a.zip"}
			if c.file != "" {
				download.File = setupArchiveFile(t, c.file)
			}
			if c.stream != "" {
				download.Stream = io.NopCloser(strings.NewReader(c.stream))
			}
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{}, Archives: &fakeArchives{download: download, err: c.err}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/archives/a/content", "", c.headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantCode != "" {
				assert.JSONEq(t, `{"code":"`+c.wantCode+`"}`, rec.Body.String())
				return
			}
			assert.Equal(t, "application/zip", rec.Header().Get("Content-Type"))
			assert.Equal(t, "attachment; filename=a.zip", rec.Header().Get("Content-Disposition"))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_archiveContent_brokenStream(t *testing.T) {
	download := archives.Download{Name: "a.zip", Stream: &failingStream{}}
	handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{}, Archives: &fakeArchives{download: download}})

	assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
		serve(handler, setupRequest(t, http.MethodGet, "/api/archives/a/content", "", nil))
	})
}

func Test_server_pinArchive(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantLabel  string
		wantBody   string
	}{
		{name: "a label", body: `{"label":"nightly"}`, wantStatus: http.StatusNoContent, wantLabel: "nightly"},
		{name: "an empty label", body: `{"label":""}`, wantStatus: http.StatusNoContent},
		{name: "100 accented characters", body: `{"label":"` + strings.Repeat("é", 100) + `"}`,
			wantStatus: http.StatusNoContent, wantLabel: strings.Repeat("é", 100)},
		{name: "101 characters", body: `{"label":"` + strings.Repeat("a", 101) + `"}`, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"label","code":"max","params":{"max":100}}]}}`},
		{name: "101 accented characters", body: `{"label":"` + strings.Repeat("é", 101) + `"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"label","code":"max","params":{"max":100}}]}}`},
		{name: "no label", body: `{}`, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"label","code":"required"}]}}`},
		{name: "another key", body: `{"label":"a","other":1}`, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"other","code":"unknown"}]}}`},
		{name: "label not a string", body: `{"label":12}`, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"label","code":"type","params":{"type":"string"}}]}}`},
		{name: "unknown name", body: `{"label":"a"}`, err: store.ErrNotFound, wantStatus: http.StatusNotFound,
			wantLabel: "a", wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeArchives{err: c.err}
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{}, Archives: fake})

			rec := serve(handler, setupRequest(t, http.MethodPut, "/api/archives/a/pin", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantLabel, fake.label)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}
