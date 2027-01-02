package api

import (
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/gen"
)

const (
	frontIndex    = "<html>front</html>"
	frontRobots   = "User-agent: *"
	frontApp      = "console.log('app')"
	frontNotFound = `{"code":"not_found"}`
)

type plainFS struct{ fs.FS }

func (f plainFS) Open(name string) (fs.File, error) {
	file, err := f.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return plainFile{file}, nil
}

type plainFile struct{ fs.File }

func setupFront() fstest.MapFS {
	return fstest.MapFS{
		"index.html":       {Data: []byte(frontIndex)},
		"assets/app-1.js":  {Data: []byte(frontApp)},
		"robots.txt":       {Data: []byte(frontRobots)},
		"notes/index.html": {Data: []byte("<html>notes</html>")},
		".env":             {Data: []byte("SECRET=1")},
		"a/.git/config":    {Data: []byte("[core]")},
	}
}

func answerText(text string) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, _ *http.Request) error {
		_, err := io.WriteString(w, text)
		return err
	}
}

func Test_server_front(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "the root is the index", target: "/", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "a path of the router is the index", target: "/notes/12", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "a directory is the index", target: "/notes", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "an assets directory is the index", target: "/assets", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "a file of the front", target: "/robots.txt", wantStatus: http.StatusOK, wantBody: frontRobots},
		{name: "a file in a directory", target: "/notes/index.html", wantStatus: http.StatusOK, wantBody: "<html>notes</html>"},
		{name: "a missing file with an extension", target: "/missing.png", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "a dot file", target: "/.env", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "a file in a dot directory", target: "/a/.git/config", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "a dot path", target: "/.well-known/x", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "an encoded dot file", target: "/%2eenv", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "an unknown api path is not the index", target: "/api/nope", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "an unknown websocket path is not the index", target: "/ws/x", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "the admin", target: "/admin/", wantStatus: http.StatusOK, wantBody: "<html>admin</html>"},
		{name: "a POST of a file is refused", method: http.MethodPost, target: "/robots.txt", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "a HEAD has no body", method: http.MethodHead, target: "/robots.txt", wantStatus: http.StatusOK, wantBody: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			method := c.method
			if method == "" {
				method = http.MethodGet
			}
			handler, _ := setupAPI(t, Config{Front: setupFront(), Admin: setupAdmin()})

			rec := serve(handler, setupRequest(t, method, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantBody, strings.TrimSpace(rec.Body.String()))
		})
	}
}

func Test_server_front_outside(t *testing.T) {
	cases := []struct {
		name         string
		target       string
		wantLocation string
	}{
		{name: "a path above the root", target: "/../x", wantLocation: "/x"},
		{name: "an empty element", target: "//x", wantLocation: "/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Front: setupFront()})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusTemporaryRedirect, rec.Code)
			assert.Equal(t, c.wantLocation, rec.Header().Get("Location"))
			assert.NotContains(t, rec.Body.String(), "SECRET")
		})
	}
}

func Test_server_front_function(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "a function of that address wins over the file", target: "/robots.txt", wantBody: "from the function"},
		{name: "another path is still the index", target: "/notes/12", wantBody: frontIndex},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			functions := map[string]Function{
				"robots": {Serve: answerText("from the function"), Address: gen.Address{Method: http.MethodGet, Path: "/robots.txt"}},
			}
			handler, _ := setupAPI(t, Config{Front: setupFront(), Functions: functions})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_front_headers(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		headers    map[string]string
		wantStatus int
		wantCache  string
		wantETag   string
		wantBody   string
	}{
		{name: "an asset is kept a year", target: "/assets/app-1.js", wantStatus: http.StatusOK,
			wantCache: keptByAll, wantETag: digestOf(frontApp), wantBody: frontApp},
		{name: "a file of the front is asked again", target: "/robots.txt", wantStatus: http.StatusOK,
			wantCache: keptChecked, wantETag: digestOf(frontRobots), wantBody: frontRobots},
		{name: "the index is asked again", target: "/notes/12", wantStatus: http.StatusOK,
			wantCache: keptChecked, wantETag: digestOf(frontIndex), wantBody: frontIndex},
		{name: "the same digest answers not modified", target: "/robots.txt",
			headers: map[string]string{"If-None-Match": `"` + digestOf(frontRobots) + `"`}, wantStatus: http.StatusNotModified,
			wantCache: keptChecked, wantETag: digestOf(frontRobots)},
		{name: "another digest is served", target: "/robots.txt",
			headers: map[string]string{"If-None-Match": `"other"`}, wantStatus: http.StatusOK,
			wantCache: keptChecked, wantETag: digestOf(frontRobots), wantBody: frontRobots},
		{name: "a range is partial", target: "/robots.txt",
			headers: map[string]string{"Range": "bytes=0-4"}, wantStatus: http.StatusPartialContent,
			wantCache: keptChecked, wantETag: digestOf(frontRobots), wantBody: "User-"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Front: setupFront()})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", c.headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantCache, rec.Header().Get("Cache-Control"))
			assert.Equal(t, `"`+c.wantETag+`"`, rec.Header().Get("ETag"))
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_front_head(t *testing.T) {
	handler, _ := setupAPI(t, Config{Front: setupFront()})

	rec := serve(handler, setupRequest(t, http.MethodHead, "/robots.txt", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, strconv.Itoa(len(frontRobots)), rec.Header().Get("Content-Length"))
	assert.Equal(t, "text/plain; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Empty(t, rec.Body.String())
}

func Test_server_front_changed(t *testing.T) {
	cases := []struct {
		name    string
		file    fstest.MapFile
		wantSum string
	}{
		{name: "a longer content", file: fstest.MapFile{Data: []byte("User-agent: *\nDisallow:")}, wantSum: digestOf("User-agent: *\nDisallow:")},
		{name: "a content of the same size, later", file: fstest.MapFile{Data: []byte("USER-AGENT: *"), ModTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, wantSum: digestOf("USER-AGENT: *")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := setupFront()
			handler, _ := setupAPI(t, Config{Front: files})
			before := serve(handler, setupRequest(t, http.MethodGet, "/robots.txt", "", nil)).Header().Get("ETag")

			files["robots.txt"] = &c.file
			after := serve(handler, setupRequest(t, http.MethodGet, "/robots.txt", "", nil)).Header().Get("ETag")

			assert.Equal(t, `"`+digestOf(frontRobots)+`"`, before)
			assert.Equal(t, `"`+c.wantSum+`"`, after)
		})
	}
}

func Test_server_front_plainFS(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "a file of the front", target: "/robots.txt", wantBody: frontRobots},
		{name: "the index of a path", target: "/notes/12", wantBody: frontIndex},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Front: plainFS{setupFront()}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_front_concurrent(t *testing.T) {
	handler, _ := setupAPI(t, Config{Front: setupFront()})
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := serve(handler, setupRequest(t, http.MethodGet, "/assets/app-1.js", "", nil))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, frontApp, rec.Body.String())
		}()
	}
	wg.Wait()
}

func Test_server_front_none(t *testing.T) {
	cases := []struct {
		name   string
		target string
	}{
		{name: "the root without a front", target: "/"},
		{name: "a file without a front", target: "/robots.txt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.Equal(t, frontNotFound, strings.TrimSpace(rec.Body.String()))
		})
	}
}

func Test_HasIndex(t *testing.T) {
	cases := []struct {
		name  string
		files fstest.MapFS
		want  bool
	}{
		{name: "an index file", files: fstest.MapFS{"index.html": {Data: []byte(frontIndex)}}, want: true},
		{name: "no index file", files: fstest.MapFS{"robots.txt": {Data: []byte(frontRobots)}}, want: false},
		{name: "an index that is a directory", files: fstest.MapFS{"index.html/x": {Data: []byte("x")}}, want: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, HasIndex(c.files))
		})
	}
}
