package api

import (
	"crypto/tls"
	"errors"
	"html"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/store"
)

const pagesIndex = `<!doctype html><html><head><title>Site</title><meta name="description" content="site">` +
	`<meta property="og:title" content="old"><meta name="twitter:card" content="summary"><meta charset="utf-8">` +
	`</head><body><svg><title>icon</title></svg></body></html>`

func pagesFront(index string) fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(index)}}
}

func fixedPage(page Page) PageFunc {
	return func(*http.Request) (Page, error) {
		return page, nil
	}
}

func Test_server_page(t *testing.T) {
	cases := []struct {
		name       string
		origin     string
		tls        bool
		head       PageFunc
		wantTags   []string
		wantAbsent []string
	}{
		{name: "a relative image is of the public origin", origin: "https://amer.example",
			head: fixedPage(Page{Title: "Note 12", Description: "A note", Image: "/c.png"}),
			wantTags: []string{`<title>Note 12</title>`, `<meta name="description" content="A note">`,
				`<meta property="og:title" content="Note 12">`, `<meta property="og:description" content="A note">`,
				`<meta property="og:image" content="https://amer.example/c.png">`,
				`<meta name="twitter:card" content="summary_large_image">`, `<meta charset="utf-8">`},
			wantAbsent: []string{`content="site"`, `content="old"`, `<meta name="twitter:card" content="summary">`}},
		{name: "a relative image is of the host without a public origin",
			head:     fixedPage(Page{Image: "/c.png"}),
			wantTags: []string{`<meta property="og:image" content="http://localhost/c.png">`}},
		{name: "a relative image is of https when the request is TLS",
			tls:      true,
			head:     fixedPage(Page{Image: "/c.png"}),
			wantTags: []string{`<meta property="og:image" content="https://localhost/c.png">`}},
		{name: "an absolute image is kept",
			origin:   "https://amer.example",
			head:     fixedPage(Page{Image: "https://x/y.png"}),
			wantTags: []string{`<meta property="og:image" content="https://x/y.png">`}},
		{name: "a protocol-relative image is kept",
			origin:   "https://amer.example",
			head:     fixedPage(Page{Image: "//x/y.png"}),
			wantTags: []string{`<meta property="og:image" content="//x/y.png">`}},
		{name: "a title alone is a summary card",
			head:       fixedPage(Page{Title: "Note 12"}),
			wantTags:   []string{`<meta name="twitter:card" content="summary">`},
			wantAbsent: []string{`content="summary_large_image"`}},
		{name: "an empty field leaves the index's own",
			head:     fixedPage(Page{Title: "Note 12"}),
			wantTags: []string{`<meta name="description" content="site">`}},
		{name: "the path value is read",
			head: func(r *http.Request) (Page, error) {
				return Page{Title: "Note " + r.PathValue("id")}, nil
			},
			wantTags: []string{`<title>Note 12</title>`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Front: pagesFront(pagesIndex), Pages: map[string]PageFunc{"/notes/{id}": c.head}, PublicOrigin: c.origin})
			req := setupRequest(t, http.MethodGet, "/notes/12", "", nil)
			if c.tls {
				req.TLS = &tls.ConnectionState{}
			}

			rec := serve(handler, req)

			assert.Equal(t, http.StatusOK, rec.Code)
			for _, tag := range c.wantTags {
				assert.Contains(t, rec.Body.String(), tag)
			}
			for _, tag := range c.wantAbsent {
				assert.NotContains(t, rec.Body.String(), tag)
			}
			assert.Contains(t, rec.Body.String(), `<body><svg><title>icon</title></svg></body></html>`)
		})
	}
}

func Test_server_page_escaped(t *testing.T) {
	title := `"><script>alert(1)</script>`
	description := `$1 & </title>`
	handler, _ := setupAPI(t, Config{Front: pagesFront(pagesIndex), Pages: map[string]PageFunc{"/notes/{id}": fixedPage(Page{Title: title, Description: description})}})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/notes/12", "", nil))

	body := rec.Body.String()
	assert.Contains(t, body, `<title>&#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;</title>`)
	assert.Contains(t, body, `<meta name="description" content="$1 &amp; &lt;/title&gt;">`)
	assert.NotContains(t, body, `<script>alert(1)</script>`)
	assert.NotContains(t, body, `$1 & </title>`)
	assert.Contains(t, html.UnescapeString(body), `<title>"><script>alert(1)</script></title>`)
	assert.Contains(t, html.UnescapeString(body), `content="$1 & </title>"`)
}

func Test_server_page_missing(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		wantBody string
	}{
		{name: "a page that does not exist is the index", method: http.MethodGet, wantBody: pagesIndex},
		{name: "a HEAD has no body", method: http.MethodHead, wantBody: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Front: pagesFront(pagesIndex), Pages: map[string]PageFunc{"/notes/{id}": func(*http.Request) (Page, error) {
				return Page{}, store.ErrNotFound
			}}})

			rec := serve(handler, setupRequest(t, c.method, "/notes/12", "", nil))

			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_page_failure(t *testing.T) {
	cases := []struct {
		name    string
		head    PageFunc
		wantLog string
	}{
		{name: "an error", head: func(*http.Request) (Page, error) {
			return Page{}, errors.New("boom")
		}, wantLog: "the head of a page failed"},
		{name: "a panic", head: func(*http.Request) (Page, error) {
			panic("boom")
		}, wantLog: "the head of a page failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, logs := setupAPI(t, Config{Front: pagesFront(pagesIndex), Pages: map[string]PageFunc{"/notes/{id}": c.head}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/notes/12", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, pagesIndex, rec.Body.String())
			assert.Contains(t, logs.String(), c.wantLog)
		})
	}
}

func Test_server_page_etag(t *testing.T) {
	cases := []struct {
		name       string
		headers    map[string]string
		wantStatus int
	}{
		{name: "the same digest answers not modified", wantStatus: http.StatusNotModified},
		{name: "another digest is served", headers: map[string]string{"If-None-Match": `"other"`}, wantStatus: http.StatusOK},
	}
	handler, _ := setupAPI(t, Config{Front: pagesFront(pagesIndex), Pages: map[string]PageFunc{"/notes/{id}": fixedPage(Page{Title: "Note"})}})
	etag := serve(handler, setupRequest(t, http.MethodGet, "/notes/12", "", nil)).Header().Get("ETag")
	assert.NotEmpty(t, etag)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			headers := c.headers
			if headers == nil {
				headers = map[string]string{"If-None-Match": etag}
			}

			rec := serve(handler, setupRequest(t, http.MethodGet, "/notes/12", "", headers))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}

func Test_server_page_root(t *testing.T) {
	cases := []struct {
		name      string
		target    string
		wantTitle string
	}{
		{name: "the root alone is the page", target: "/", wantTitle: "<title>Home</title>"},
		{name: "a path of no page is the index", target: "/notes/12", wantTitle: "<title>Site</title>"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Front: pagesFront(pagesIndex), Pages: map[string]PageFunc{"/{$}": fixedPage(Page{Title: "Home"})}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), c.wantTitle)
		})
	}
}

func Test_server_page_fileWins(t *testing.T) {
	files := pagesFront(pagesIndex)
	files["notes/12"] = &fstest.MapFile{Data: []byte("raw")}
	handler, _ := setupAPI(t, Config{Front: files, Pages: map[string]PageFunc{"/notes/{id}": fixedPage(Page{Title: "Note"})}})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/notes/12", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "raw", rec.Body.String())
}

func Test_server_page_noHead(t *testing.T) {
	const index = `<html><title>Site</title></html>`
	handler, logs := setupAPI(t, Config{Front: pagesFront(index), Pages: map[string]PageFunc{"/notes/{id}": fixedPage(Page{Title: "Note"})}})

	for range 3 {
		rec := serve(handler, setupRequest(t, http.MethodGet, "/notes/12", "", nil))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, index, rec.Body.String())
	}
	assert.Equal(t, 1, strings.Count(logs.String(), "has no </head>"))
}

func Test_server_private_page(t *testing.T) {
	handler, _ := setupAPI(t, Config{
		Front: pagesFront(pagesIndex),
		Pages: map[string]PageFunc{
			"/public": fixedPage(Page{Title: "Public"}),
			"/shared/{token}": func(r *http.Request) (Page, error) {
				if r.PathValue("token") != "valid" {
					return Page{}, store.ErrNotFound
				}
				return Page{Title: "A & B"}, nil
			},
		},
		PrivatePages: map[string]bool{"/shared/{token}": true},
	})
	for _, c := range []struct {
		method, path string
		status       int
		body         string
	}{
		{http.MethodGet, "/shared/valid", http.StatusOK, "<title>A &amp; B</title>"},
		{http.MethodGet, "/shared/expired", http.StatusNotFound, pagesIndex},
		{http.MethodHead, "/shared/valid", http.StatusOK, ""},
	} {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			req := setupRequest(t, c.method, c.path, "", nil)
			req.Header.Set("If-None-Match", "*")
			rec := serve(handler, req)
			assert.Equal(t, c.status, rec.Code)
			assert.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))
			assert.Equal(t, "noindex, nofollow, noarchive", rec.Header().Get("X-Robots-Tag"))
			assert.Empty(t, rec.Header().Get("ETag"))
			if c.body == "" {
				assert.Empty(t, rec.Body.String())
			} else {
				assert.Contains(t, rec.Body.String(), c.body)
			}
		})
	}
	public := serve(handler, setupRequest(t, http.MethodGet, "/public", "", nil))
	assert.Equal(t, keptChecked, public.Header().Get("Cache-Control"))
	assert.Empty(t, public.Header().Get("X-Robots-Tag"))
	assert.NotEmpty(t, public.Header().Get("ETag"))
}
