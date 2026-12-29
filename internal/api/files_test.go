package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type fakeFiles struct {
	refuseSend bool
	found      store.FoundFile
	findErr    error
	page       store.Page
	err        error
	by         rules.Who
	who        rules.Who
	file       store.NewFile
	id         string
	base       int64
	edit       store.FileEdit
	listed     int
	deleted    int
}

func (f *fakeFiles) MaySendFiles(rules.Who) bool {
	return !f.refuseSend
}

func (f *fakeFiles) FindFile(_ context.Context, id string, who rules.Who) (store.FoundFile, error) {
	f.id, f.who = id, who
	return f.found, f.findErr
}

func (f *fakeFiles) ListFiles(context.Context, url.Values) (store.Page, error) {
	f.listed++
	return f.page, nil
}

func (f *fakeFiles) CreateFile(_ context.Context, by rules.Who, file store.NewFile) (store.Record, error) {
	f.by, f.file = by, file
	return store.Record{"id": "a"}, f.err
}

func (f *fakeFiles) UpdateFile(_ context.Context, by rules.Who, id string, base int64, edit store.FileEdit) (store.Record, error) {
	f.by, f.id, f.base, f.edit = by, id, base, edit
	return store.Record{"id": "a"}, f.err
}

func (f *fakeFiles) DeleteFile(_ context.Context, by rules.Who, id string, base int64) error {
	f.by, f.id, f.base = by, id, base
	f.deleted++
	return f.err
}

type unreadBody struct{ t *testing.T }

func (b unreadBody) Read([]byte) (int, error) {
	b.t.Error("the body was read")
	return 0, io.EOF
}

type cookieSignIn struct{ *fakeSignIn }

func (s cookieSignIn) Caller(w http.ResponseWriter, r *http.Request) auth.Caller {
	http.SetCookie(w, &http.Cookie{Name: "sid", Value: "2"})
	return s.fakeSignIn.Caller(w, r)
}

func setupFileAPI(t *testing.T, config Config) (http.Handler, string, *bytes.Buffer) {
	t.Helper()
	workDir := t.TempDir()
	contents, err := files.Open(workDir)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, contents.Close()) })
	if config.Files == nil {
		config.Files = &fakeFiles{}
	}
	if config.Contents == nil {
		config.Contents = contents
	}
	if config.MaxFileBytes == nil {
		config.MaxFileBytes = bytesOf(1 << 20)
	}
	handler, logs := setupAPI(t, config)
	return handler, filepath.Join(workDir, "files"), logs
}

func unreadRequest(t *testing.T, method, target string, length int64) *http.Request {
	t.Helper()
	req := setupRequest(t, method, target, "", nil)
	req.Body = io.NopCloser(unreadBody{t})
	req.ContentLength = length
	return req
}

func assertNoContents(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func digestOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func pointerTo[T any](value T) *T {
	return &value
}

func Test_server_listFiles(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
	}{
		{name: "visitor", caller: callerVisitor, wantStatus: http.StatusUnauthorized},
		{name: "editor", caller: callerEditor, wantStatus: http.StatusForbidden},
		{name: "administrator", caller: callerAdmin, wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{}
			handler, _, _ := setupFileAPI(t, Config{Files: fake, SignIn: &fakeSignIn{caller: c.caller}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/files", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantStatus == http.StatusOK, fake.listed == 1)
		})
	}
}

func Test_server_createFile(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "a file sent", target: "/api/files?name=a.png&private=true", body: "hello",
			wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "name missing", target: "/api/files", body: "hello",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"required"}`)},
		{name: "empty name", target: "/api/files?name=", body: "hello",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"min","params":{"min":1}}`)},
		{name: "256 characters", target: "/api/files?name=" + strings.Repeat("a", 256), body: "hello",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"max","params":{"max":255}}`)},
		{name: "255 two-byte characters", target: "/api/files?name=" + url.QueryEscape(strings.Repeat("é", 255)), body: "hello",
			wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "a control character", target: "/api/files?name=" + url.QueryEscape("a\nb"), body: "hello",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"pattern"}`)},
		{name: "private not a boolean", target: "/api/files?name=a.png&private=maybe", body: "hello",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"private","code":"type","params":{"type":"boolean"}}`)},
		{name: "unknown parameter", target: "/api/files?name=a.png&x=1", body: "hello",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
		{name: "empty body", target: "/api/files?name=a.png", body: "",
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})

			rec := serve(handler, setupRequest(t, http.MethodPost, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			if c.wantStatus != http.StatusCreated {
				assert.Zero(t, fake.file)
				assertNoContents(t, dir)
			}
		})
	}
}

func Test_server_createFile_stored(t *testing.T) {
	fake := &fakeFiles{}
	handler, dir, _ := setupFileAPI(t, Config{Files: fake})

	rec := serve(handler, setupRequest(t, http.MethodPost, "/api/files?name=a.png&private=true", "hello", nil))

	require.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, rules.Who{Administrator: true, Roles: []string{"admin"}}, fake.by)
	assert.Equal(t, "a.png", fake.file.Name)
	assert.True(t, fake.file.Private)
	assert.Equal(t, int64(len("hello")), fake.file.Source.(store.FileData).Size)
	assert.Equal(t, digestOf("hello"), fake.file.Source.(store.FileData).Digest)
	assert.Equal(t, "text/plain", fake.file.Source.(store.FileData).Type)
	kept, err := os.ReadFile(filepath.Join(dir, fake.file.Source.(store.FileData).Content))
	require.NoError(t, err)
	assert.Equal(t, "hello", string(kept))
}

func Test_server_createFile_announced(t *testing.T) {
	handler, dir, _ := setupFileAPI(t, Config{MaxFileBytes: bytesOf(4)})

	rec := serve(handler, unreadRequest(t, http.MethodPost, "/api/files?name=a.png", 8))

	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	assert.JSONEq(t, `{"code":"too_large"}`, rec.Body.String())
	assertNoContents(t, dir)
}

func Test_server_replaceFile(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "the new content", target: "/api/files/a?_version=2",
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`},
		{name: "without version", target: "/api/files/a",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"required"}`)},
		{name: "version 0", target: "/api/files/a?_version=0",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"min","params":{"min":1}}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _, _ := setupFileAPI(t, Config{Files: &fakeFiles{}})

			rec := serve(handler, setupRequest(t, http.MethodPut, c.target, "hello", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_replaceFile_stored(t *testing.T) {
	fake := &fakeFiles{found: store.FoundFile{Record: store.Record{schema.FileName: "a.png"}}}
	handler, dir, _ := setupFileAPI(t, Config{Files: fake})

	rec := serve(handler, setupRequest(t, http.MethodPut, "/api/files/a?_version=2", "hello", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "a", fake.id)
	assert.Equal(t, int64(2), fake.base)
	require.NotNil(t, fake.edit.Source)
	assert.Equal(t, digestOf("hello"), fake.edit.Source.(store.FileData).Digest)
	kept, err := os.ReadFile(filepath.Join(dir, fake.edit.Source.(store.FileData).Content))
	require.NoError(t, err)
	assert.Equal(t, "hello", string(kept))
}

func Test_server_updateFile(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
		want       *store.FileEdit
	}{
		{name: "a new name", body: `{"_version":1,"name":"b"}`,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`, want: &store.FileEdit{Name: pointerTo("b")}},
		{name: "private", body: `{"_version":1,"private":true}`,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`, want: &store.FileEdit{Private: pointerTo(true)}},
		{name: "a new url", body: `{"_version":1,"url":"https://youtu.be/dQw4w9WgXcQ"}`,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`,
			want: &store.FileEdit{Source: store.Link{URL: "https://youtu.be/dQw4w9WgXcQ", Type: "link/video"}}},
		{name: "a url refused", body: `{"_version":1,"url":"ftp://a.b"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"url","code":"pattern"}`)},
		{name: "name not a text", body: `{"_version":1,"name":5}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"type","params":{"type":"string"}}`)},
		{name: "private not a boolean", body: `{"_version":1,"private":"yes"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"private","code":"type","params":{"type":"boolean"}}`)},
		{name: "an empty name", body: `{"_version":1,"name":""}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"min","params":{"min":1}}`)},
		{name: "unknown key", body: `{"_version":1,"name":"b","x":1}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
		{name: "neither name nor private", body: `{"_version":1}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"required"}`)},
		{name: "without version", body: `{"name":"b"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"required"}`)},
		{name: "version 0", body: `{"_version":0,"name":"b"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"min","params":{"min":1}}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{}
			handler, _, _ := setupFileAPI(t, Config{Files: fake})

			rec := serve(handler, setupRequest(t, http.MethodPatch, "/api/files/a", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			if c.want == nil {
				assert.Empty(t, fake.id)
				return
			}
			assert.Equal(t, *c.want, fake.edit)
			assert.Equal(t, int64(1), fake.base)
		})
	}
}

func Test_server_deleteFile(t *testing.T) {
	cases := []struct {
		name        string
		target      string
		wantStatus  int
		wantBody    string
		wantDeleted bool
	}{
		{name: "delete", target: "/api/files/a?_version=3", wantStatus: http.StatusNoContent, wantDeleted: true},
		{name: "without version", target: "/api/files/a", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"_version","code":"required"}`)},
		{name: "version 0", target: "/api/files/a?_version=0", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"_version","code":"min","params":{"min":1}}`)},
		{name: "another parameter", target: "/api/files/a?_version=1&as=visitor", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{}
			handler, _, _ := setupFileAPI(t, Config{Files: fake})

			rec := serve(handler, setupRequest(t, http.MethodDelete, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody == "" {
				assert.Empty(t, rec.Body.String())
			} else {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
			assert.Equal(t, c.wantDeleted, fake.deleted == 1)
			if c.wantDeleted {
				assert.Equal(t, int64(3), fake.base)
				assert.Equal(t, "a", fake.id)
			}
		})
	}
}

func Test_server_fileWrites_access(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		caller     auth.Caller
		files      *fakeFiles
		wantStatus int
	}{
		{name: "send, visitor", method: http.MethodPost, target: "/api/files?name=a.png", caller: callerVisitor,
			files: &fakeFiles{}, wantStatus: http.StatusUnauthorized},
		{name: "send, unavailable provider", method: http.MethodPost, target: "/api/files?name=a.png", caller: callerUnavailable,
			files: &fakeFiles{}, wantStatus: http.StatusServiceUnavailable},
		{name: "send, no right", method: http.MethodPost, target: "/api/files?name=a.png", caller: callerAdmin,
			files: &fakeFiles{refuseSend: true}, wantStatus: http.StatusForbidden},
		{name: "replace, visitor", method: http.MethodPut, target: "/api/files/a?_version=1", caller: callerVisitor,
			files: &fakeFiles{}, wantStatus: http.StatusUnauthorized},
		{name: "replace, no right", method: http.MethodPut, target: "/api/files/a?_version=1", caller: callerAdmin,
			files: &fakeFiles{refuseSend: true}, wantStatus: http.StatusForbidden},
		{name: "replace, not openable", method: http.MethodPut, target: "/api/files/a?_version=1", caller: callerAdmin,
			files: &fakeFiles{findErr: store.ErrNotFound}, wantStatus: http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, dir, _ := setupFileAPI(t, Config{Files: c.files, SignIn: &fakeSignIn{caller: c.caller}})

			rec := serve(handler, unreadRequest(t, c.method, c.target, 5))

			assert.Equal(t, c.wantStatus, rec.Code)
			assertNoContents(t, dir)
		})
	}
}

func Test_server_fileRefused(t *testing.T) {
	conflict := &store.ConflictError{Current: store.Record{"id": "a"}}
	invalid := &store.InvalidError{Problems: []schema.Problem{{Path: "name", Code: schema.CodeRequired}}}
	cases := []struct {
		name       string
		method     string
		target     string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "send, conflict", method: http.MethodPost, target: "/api/files?name=a.png", err: conflict,
			wantStatus: http.StatusConflict, wantBody: `{"code":"conflict","params":{"current":{"id":"a"}}}`},
		{name: "send, forbidden", method: http.MethodPost, target: "/api/files?name=a.png", err: store.ErrForbidden,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "send, invalid", method: http.MethodPost, target: "/api/files?name=a.png", err: invalid,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"required"}`)},
		{name: "replace, conflict", method: http.MethodPut, target: "/api/files/a?_version=1", err: conflict,
			wantStatus: http.StatusConflict, wantBody: `{"code":"conflict","params":{"current":{"id":"a"}}}`},
		{name: "replace, forbidden", method: http.MethodPut, target: "/api/files/a?_version=1", err: store.ErrForbidden,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{err: c.err, found: store.FoundFile{Record: store.Record{schema.FileName: "a.png"}}}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})

			rec := serve(handler, setupRequest(t, c.method, c.target, "hello", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assertNoContents(t, dir)
		})
	}
}

func Test_server_fileBodyLimit(t *testing.T) {
	eleven := strings.Repeat("a", 11<<20)
	cases := []struct {
		name          string
		maxFileBytes  int64
		method        string
		target        string
		body          string
		contentLength int64
		wantStatus    int
		wantBody      string
	}{
		{name: "an 11 MiB content under the limit", maxFileBytes: 12 << 20, method: http.MethodPost,
			target: "/api/files?name=a.png", body: eleven, wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "a chunked body over the limit", maxFileBytes: 4, method: http.MethodPost,
			target: "/api/files?name=a.png", body: "hello world", contentLength: -1,
			wantStatus: http.StatusRequestEntityTooLarge, wantBody: `{"code":"too_large"}`},
		{name: "an empty body", method: http.MethodPost, target: "/api/files?name=a.png",
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid"}`},
		{name: "an 11 MiB patch over the body limit", maxFileBytes: 12 << 20, method: http.MethodPatch,
			target: "/api/files/a", body: `{"_version":1,"name":"` + eleven + `"}`,
			wantStatus: http.StatusRequestEntityTooLarge, wantBody: `{"code":"too_large"}`},
		{name: "an 11 MiB record over the body limit", maxFileBytes: 12 << 20, method: http.MethodPost,
			target: "/api/table/items", body: `{"a":"` + eleven + `"}`,
			wantStatus: http.StatusRequestEntityTooLarge, wantBody: `{"code":"too_large"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, dir, _ := setupFileAPI(t, Config{MaxFileBytes: bytesOf(c.maxFileBytes), Writes: &fakeWrites{}})
			req := setupRequest(t, c.method, c.target, c.body, nil)
			if c.contentLength != 0 {
				req.ContentLength = c.contentLength
			}

			rec := serve(handler, req)

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			if c.wantStatus != http.StatusCreated {
				assertNoContents(t, dir)
			}
		})
	}
}

func bytesOf(n int64) func() int64 {
	if n == 0 {
		return nil
	}
	return func() int64 { return n }
}
