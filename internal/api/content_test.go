package api

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	contentID   = "0190a6a4-6b5e-7c1a-9d3f-2e4b5c6d7e8f"
	contentText = "hello world"
	sandboxed   = "default-src 'none'; img-src 'self'; media-src 'self'; object-src 'self'; " +
		"style-src 'unsafe-inline'; sandbox"
	unsandboxed = "default-src 'none'; img-src 'self'; media-src 'self'; object-src 'self'; " +
		"style-src 'unsafe-inline'"
	contentTarget = "/api/files/a"
)

func foundFile(public bool, mediaType, name string) store.FoundFile {
	return store.FoundFile{
		Record: store.Record{
			schema.FileName:   name,
			schema.FileType:   mediaType,
			schema.FileDigest: digestOf(contentText),
		},
		Content: contentID,
		Public:  public,
	}
}

func keepContent(t *testing.T, dir string) {
	t.Helper()
	keepBody(t, dir, []byte(contentText))
}

func keepBody(t *testing.T, dir string, body []byte) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, contentID), body, 0o600))
}

func Test_server_fileContent(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		headers    map[string]string
		findErr    error
		wantStatus int
		wantBody   string
	}{
		{name: "the whole content", wantStatus: http.StatusOK, wantBody: contentText},
		{name: "a range", headers: map[string]string{"Range": "bytes=0-4"}, wantStatus: http.StatusPartialContent, wantBody: "hello"},
		{name: "a range out of the content", headers: map[string]string{"Range": "bytes=50-60"}, wantStatus: http.StatusRequestedRangeNotSatisfiable},
		{name: "the content already held", headers: map[string]string{"If-None-Match": `"` + digestOf(contentText) + `"`},
			wantStatus: http.StatusNotModified},
		{name: "a head", method: http.MethodHead, wantStatus: http.StatusOK},
		{name: "a file not found", findErr: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{found: foundFile(true, "text/plain", "a.txt"), findErr: c.findErr}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})
			keepContent(t, dir)

			rec := serve(handler, setupRequest(t, methodOf(c.method), contentTarget, "", c.headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.Equal(t, c.wantBody, rec.Body.String())
			}
			if c.method == http.MethodHead {
				assert.Empty(t, rec.Body.String())
			}
		})
	}
}

func methodOf(method string) string {
	if method == "" {
		return http.MethodGet
	}
	return method
}

func Test_server_fileContent_headers(t *testing.T) {
	cases := []struct {
		name            string
		mediaType       string
		fileName        string
		query           string
		wantType        string
		wantDisposition string
	}{
		{name: "an image", mediaType: "image/png", fileName: "a.png", wantType: "image/png", wantDisposition: "inline; filename=a.png"},
		{name: "an audio", mediaType: "audio/mpeg", fileName: "a.mp3", wantType: "audio/mpeg", wantDisposition: "inline; filename=a.mp3"},
		{name: "a video", mediaType: "video/mp4", fileName: "a.mp4", wantType: "video/mp4", wantDisposition: "inline; filename=a.mp4"},
		{name: "a pdf", mediaType: "application/pdf", fileName: "a.pdf", wantType: "application/pdf", wantDisposition: "inline; filename=a.pdf"},
		{name: "a text", mediaType: "text/plain", fileName: "a.txt", wantType: "text/plain; charset=utf-8", wantDisposition: "inline; filename=a.txt"},
		{name: "an svg", mediaType: "image/svg+xml", fileName: "a.svg", wantType: "image/svg+xml", wantDisposition: "attachment; filename=a.svg"},
		{name: "an html page", mediaType: "text/html", fileName: "a.html", wantType: "text/html", wantDisposition: "attachment; filename=a.html"},
		{name: "a csv", mediaType: "text/csv", fileName: "a.csv", wantType: "text/csv", wantDisposition: "attachment; filename=a.csv"},
		{name: "an archive", mediaType: "application/zip", fileName: "a.zip", wantType: "application/zip", wantDisposition: "attachment; filename=a.zip"},
		{name: "an image downloaded", mediaType: "image/png", fileName: "a.png", query: "?download=true",
			wantType: "image/png", wantDisposition: "attachment; filename=a.png"},
		{name: "a name not in ASCII", mediaType: "image/png", fileName: "é.png",
			wantType: "image/png", wantDisposition: "inline; filename*=utf-8''%C3%A9.png"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{found: foundFile(true, c.mediaType, c.fileName)}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})
			keepContent(t, dir)

			rec := serve(handler, setupRequest(t, http.MethodGet, contentTarget+c.query, "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantType, rec.Header().Get("Content-Type"))
			assert.Equal(t, c.wantDisposition, rec.Header().Get("Content-Disposition"))
			wantPolicy := sandboxed
			if c.mediaType == "application/pdf" {
				wantPolicy = unsandboxed
			}
			assert.Equal(t, wantPolicy, rec.Header().Get("Content-Security-Policy"))
			assert.Equal(t, `"`+digestOf(contentText)+`"`, rec.Header().Get("ETag"))
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		})
	}
}

func Test_server_fileContent_cache(t *testing.T) {
	const (
		immutable = "public, max-age=31536000, immutable"
		askAgain  = "private, no-cache"
	)
	digest := digestOf(contentText)
	cases := []struct {
		name      string
		target    string
		headers   map[string]string
		public    bool
		findErr   error
		renewal   bool
		wantCache string
	}{
		{name: "the digest of a public file", target: contentTarget + "?v=" + digest, public: true, wantCache: immutable},
		{name: "another digest", target: contentTarget + "?v=other", public: true, wantCache: askAgain},
		{name: "no digest", target: contentTarget, public: true, wantCache: askAgain},
		{name: "a file not public", target: contentTarget + "?v=" + digest, wantCache: askAgain},
		{name: "a session renewed by the answer", target: contentTarget + "?v=" + digest + "&as=admin", public: true,
			renewal: true, wantCache: askAgain},
		{name: "an administrator's answer without renewal", target: contentTarget + "?v=" + digest + "&as=admin", public: true,
			wantCache: immutable},
		{name: "a file not found", target: contentTarget + "?v=" + digest, public: true, findErr: store.ErrNotFound,
			wantCache: askAgain},
		{name: "a range out of the content", target: contentTarget + "?v=" + digest, public: true,
			headers: map[string]string{"Range": "bytes=50-60"}, wantCache: askAgain},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var signIn SignIn = &fakeSignIn{caller: callerAdmin}
			if c.renewal {
				signIn = cookieSignIn{&fakeSignIn{caller: callerAdmin}}
			}
			fake := &fakeFiles{found: foundFile(c.public, "text/plain", "a.txt"), findErr: c.findErr}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake, SignIn: signIn})
			keepContent(t, dir)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", c.headers))

			assert.Equal(t, c.wantCache, rec.Header().Get("Cache-Control"))
		})
	}
}

func Test_server_fileContent_query(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		wantStatus int
		wantBody   string
		wantWho    rules.Who
	}{
		{name: "as a visitor", target: contentTarget + "?as=visitor", caller: callerAdmin, wantStatus: http.StatusOK},
		{name: "an unknown as", target: contentTarget + "?as=other", caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
		{name: "download not a boolean", target: contentTarget + "?download=maybe", caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"download","code":"type","params":{"type":"boolean"}}`)},
		{name: "an unknown parameter", target: contentTarget + "?x=1", caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
		{name: "as the administrator, signed out", target: contentTarget + "?as=admin", caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "as the administrator, not one", target: contentTarget + "?as=admin", caller: callerEditor,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{found: foundFile(true, "text/plain", "a.txt")}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake, SignIn: &fakeSignIn{caller: c.caller}})
			keepContent(t, dir)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
			if c.wantStatus == http.StatusOK {
				assert.Equal(t, rules.Who{}, fake.who)
			}
		})
	}
}

func Test_server_fileContent_gone(t *testing.T) {
	fake := &fakeFiles{found: foundFile(true, "text/plain", "a.txt")}
	handler, _, logs := setupFileAPI(t, Config{Files: fake})

	rec := serve(handler, setupRequest(t, http.MethodGet, contentTarget, "", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"code":"not_found"}`, rec.Body.String())
	assert.Contains(t, logs.String(), "file=a content="+contentID)
}
