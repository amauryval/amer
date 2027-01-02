//go:build authdemo

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

var listening = regexp.MustCompile(`msg=Listening address=(\S+)`)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type scene struct {
	base  string
	admin *http.Client
	none  *http.Client
}

func setupExample(t *testing.T) (*amer.App, string) {
	t.Helper()
	logs := &syncBuffer{}
	app := newApp(amer.Options{
		WorkDir: t.TempDir(),
		Logger:  slog.New(slog.NewTextHandler(logs, nil)),
		Auth:    amer.Auth{Demo: true},
	})
	return app, startApp(t, app, logs)
}

func startApp(t *testing.T, app *amer.App, logs *syncBuffer) string {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-done)
	})
	require.Eventually(t, func() bool { return listeningAddress(logs.String()) != "" }, 5*time.Second, 5*time.Millisecond)

	return "http://" + listeningAddress(logs.String())
}

func listeningAddress(logs string) string {
	match := listening.FindStringSubmatch(logs)
	if match == nil {
		return ""
	}
	return match[1]
}

func setupBrowser() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func setupUser(t *testing.T, base, account string) *http.Client {
	t.Helper()
	browser := setupBrowser()
	status, _ := call(t, browser, http.MethodGet, base+"/api/auth/login?account="+account+"&return_to=/admin/", "")
	require.Equal(t, http.StatusFound, status)
	return browser
}

func setupScene(t *testing.T) scene {
	t.Helper()
	_, base := setupExample(t)
	return scene{base: base, admin: setupUser(t, base, "demo-admin"), none: setupUser(t, base, "demo-none")}
}

func setupItem(t *testing.T, base string, client *http.Client, title string) item {
	t.Helper()
	status, body := call(t, client, http.MethodPost, base+"/items", `{"title":"`+title+`"}`)
	require.Equal(t, http.StatusCreated, status)
	var created item
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	return created
}

func setupOversizedBody() string {
	return `{"title":"` + strings.Repeat("a", 10<<20) + `"}`
}

func titlesOf(items []item) []string {
	titles := []string{}
	for _, i := range items {
		titles = append(titles, i.Title)
	}
	return titles
}

func call(t *testing.T, client *http.Client, method, url, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	content, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(content)
}

func Test_Items_Visitor(t *testing.T) {
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "the list", method: http.MethodGet, path: "/items"},
		{name: "an item", method: http.MethodGet, path: "/items/x"},
		{name: "a creation", method: http.MethodPost, path: "/items", body: `{"title":"x"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, base := setupExample(t)
			status, body := call(t, setupBrowser(), c.method, base+c.path, c.body)
			assert.Equal(t, http.StatusUnauthorized, status)
			assert.JSONEq(t, `{"code":"unauthenticated"}`, body)
		})
	}
}

func Test_Items_Create(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "the owner is the caller", body: `{"title":"first"}`},
		{name: "an owner sent is ignored", body: `{"title":"first","owner":"zz"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupScene(t)
			status, body := call(t, s.none, http.MethodPost, s.base+"/items", c.body)
			require.Equal(t, http.StatusCreated, status)
			var created item
			require.NoError(t, json.Unmarshal([]byte(body), &created))
			assert.Equal(t, int64(1), created.Version)
			assert.Equal(t, "first", created.Title)
			assert.Equal(t, "demo-none", created.Owner)
		})
	}
}

func Test_Items_CreateInvalid(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "an empty title", body: `{"title":""}`, wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"title","code":"min","params":{"min":1}}]}}`},
		{name: "no title", body: `{}`, wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"title","code":"required"}]}}`},
		{name: "a title that is not text", body: `{"title":3}`, wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"title","code":"type","params":{"type":"text"}}]}}`},
		{name: "a body that is not JSON", body: `nope`, wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"","code":"type","params":{"type":"object"}}]}}`},
		{name: "a body over 10 MiB", body: setupOversizedBody(), wantStatus: http.StatusRequestEntityTooLarge, wantBody: `{"code":"too_large"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupScene(t)
			status, body := call(t, s.none, http.MethodPost, s.base+"/items", c.body)
			assert.Equal(t, c.wantStatus, status)
			assert.JSONEq(t, c.wantBody, body)
		})
	}
}

func Test_Items_List(t *testing.T) {
	s := setupScene(t)
	setupItem(t, s.base, s.admin, "a1")
	setupItem(t, s.base, s.none, "n1")
	setupItem(t, s.base, s.none, "n2")
	cases := []struct {
		name       string
		client     *http.Client
		wantTitles []string
	}{
		{name: "an administrator gets their own only", client: s.admin, wantTitles: []string{"a1"}},
		{name: "a user gets their own only, newest first", client: s.none, wantTitles: []string{"n2", "n1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := call(t, c.client, http.MethodGet, s.base+"/items", "")
			require.Equal(t, http.StatusOK, status)
			var items []item
			require.NoError(t, json.Unmarshal([]byte(body), &items))
			assert.Equal(t, c.wantTitles, titlesOf(items))
		})
	}
}

func Test_Items_ListEmpty(t *testing.T) {
	s := setupScene(t)
	status, body := call(t, s.none, http.MethodGet, s.base+"/items", "")
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `[]`, body)
}

func Test_Items_Get(t *testing.T) {
	s := setupScene(t)
	own := setupItem(t, s.base, s.none, "n1")
	other := setupItem(t, s.base, s.admin, "a1")
	cases := []struct {
		name       string
		id         string
		wantStatus int
		wantTitle  string
		wantBody   string
	}{
		{name: "an item of its own", id: own.ID, wantStatus: http.StatusOK, wantTitle: "n1"},
		{name: "an item of another user is not found", id: other.ID, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := call(t, s.none, http.MethodGet, s.base+"/items/"+c.id, "")
			assert.Equal(t, c.wantStatus, status)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, body)
			}
			if c.wantTitle != "" {
				var got item
				require.NoError(t, json.Unmarshal([]byte(body), &got))
				assert.Equal(t, c.wantTitle, got.Title)
			}
		})
	}
}

func Test_Items_TableClosed(t *testing.T) {
	s := setupScene(t)
	status, _ := call(t, s.none, http.MethodGet, s.base+"/api/table/sample_items", "")
	assert.Equal(t, http.StatusNotFound, status)
}

func Test_Items_AdminUpdate(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
		wantTitle  string
	}{
		{name: "the owner cannot change", body: `{"_version":1,"owner":"other"}`, wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"owner_kept"}`, wantTitle: "n1"},
		{name: "the title changes, the owner stays", body: `{"_version":1,"title":"b"}`, wantStatus: http.StatusOK, wantTitle: "b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupScene(t)
			created := setupItem(t, s.base, s.none, "n1")
			status, body := call(t, s.admin, http.MethodPatch, s.base+"/api/table/sample_items/"+created.ID, c.body)
			assert.Equal(t, c.wantStatus, status)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, body)
			}
			status, body = call(t, s.none, http.MethodGet, s.base+"/items/"+created.ID, "")
			require.Equal(t, http.StatusOK, status)
			var got item
			require.NoError(t, json.Unmarshal([]byte(body), &got))
			assert.Equal(t, c.wantTitle, got.Title)
			assert.Equal(t, "demo-none", got.Owner)
		})
	}
}

func Test_Items_WriteUnsigned(t *testing.T) {
	app, _ := setupExample(t)
	err := app.Write(t.Context(), func(tx *amer.Tx) error {
		_, err := tx.Create("sample_items", amer.Record{"title": "a"})
		return err
	})
	var refusal *amer.Refusal
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, "unsigned", refusal.Code)
}
