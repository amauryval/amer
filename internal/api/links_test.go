package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func Test_server_createLink(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "a link sent", body: `{"url":"https://youtu.be/dQw4w9WgXcQ","name":"a"}`,
			wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "a private link", body: `{"url":"https://a.test/a.html","name":"a","private":true}`,
			wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "unknown key", body: `{"url":"https://a.test/a.html","name":"a","x":1}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
		{name: "url and name missing", body: `{}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"url","code":"required"},{"path":"name","code":"required"}`)},
		{name: "url and name not texts", body: `{"url":5,"name":6}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(
				`{"path":"url","code":"type","params":{"type":"string"}},{"path":"name","code":"type","params":{"type":"string"}}`)},
		{name: "private not a boolean", body: `{"url":"https://a.test/a.html","name":"a","private":"yes"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"private","code":"type","params":{"type":"boolean"}}`)},
		{name: "an address refused", body: `{"url":"ftp://a.b","name":"a"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"url","code":"pattern"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/files/links", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			if c.wantStatus != http.StatusCreated {
				assert.Zero(t, fake.file)
				assertNoContents(t, dir)
			}
		})
	}
}

func Test_server_createLink_stored(t *testing.T) {
	fake := &fakeFiles{}
	handler, _, _ := setupFileAPI(t, Config{Files: fake})

	serve(handler, setupRequest(t, http.MethodPost, "/api/files/links",
		`{"url":"https://youtu.be/dQw4w9WgXcQ","name":"a.html","private":true}`, nil))

	assert.Equal(t, store.NewFile{Name: "a.html", Private: true,
		Source: store.Link{URL: "https://youtu.be/dQw4w9WgXcQ", Type: "link/video"}}, fake.file)
}

func Test_server_createLink_access(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		files      *fakeFiles
		wantStatus int
	}{
		{name: "a visitor", caller: callerVisitor, files: &fakeFiles{}, wantStatus: http.StatusUnauthorized},
		{name: "no right to send", caller: callerAdmin, files: &fakeFiles{refuseSend: true}, wantStatus: http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, dir, _ := setupFileAPI(t, Config{Files: c.files, SignIn: &fakeSignIn{caller: c.caller}})

			rec := serve(handler, unreadRequest(t, http.MethodPost, "/api/files/links", 5))

			assert.Equal(t, c.wantStatus, rec.Code)
			assertNoContents(t, dir)
		})
	}
}

func Test_server_linkRead(t *testing.T) {
	link := store.FoundFile{Record: store.Record{schema.FileURL: "https://a.test/a.html"}, Link: true}
	cases := []struct {
		name       string
		method     string
		target     string
		fake       *fakeFiles
		wantStatus int
		wantBody   string
	}{
		{name: "a link read", method: http.MethodGet, target: "/api/files/a", fake: &fakeFiles{found: link},
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"url","code":"read_only"}`)},
		{name: "a link replaced", method: http.MethodPut, target: "/api/files/a?_version=1", fake: &fakeFiles{found: link},
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"url","code":"read_only"}`)},
		{name: "links is no file identifier", method: http.MethodGet, target: "/api/files/links",
			fake: &fakeFiles{findErr: store.ErrNotFound}, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, dir, _ := setupFileAPI(t, Config{Files: c.fake})

			rec := serve(handler, unreadRequest(t, c.method, c.target, 5))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assertNoContents(t, dir)
		})
	}
}
