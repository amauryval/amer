package api

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const adminPrefix = "/admin/"

// CheckAppHomePath accepts an optional path rooted at the origin.
func CheckAppHomePath(path string) error {
	if path == "" {
		return nil
	}
	if _, err := url.ParseRequestURI(path); err != nil || !strings.HasPrefix(path, "/") ||
		strings.HasPrefix(path, "//") || strings.ContainsAny(path, "\\?# ") {
		return fmt.Errorf("app home path %q: expected a same-origin path such as / or /app/", path)
	}
	return nil
}

// adminPolicy lets the admin load its own files alone, its images also being data and blobs, reach
// the origin of the background of the maps, and send a form to itself and, for the logout, on to the
// provider.
func adminPolicy(signIn SignIn, mapOrigin string) string {
	connect, images, formAction := "'self'", "'self' data: blob:", "'self'"
	if mapOrigin != "" {
		connect += " " + mapOrigin
		images += " " + mapOrigin
	}
	if signIn.ProviderOrigin() != "" {
		formAction += " " + signIn.ProviderOrigin()
	}
	return "default-src 'self'; connect-src " + connect + "; img-src " + images + "; worker-src 'self'; " +
		"object-src 'none'; base-uri 'none'; form-action " + formAction + "; frame-ancestors 'none'"
}

// mapOrigin is the origin of the background in the settings in place, "" for none.
func (s *server) mapOrigin() string {
	if s.settings == nil {
		return ""
	}
	return s.settings.Current().MapOrigin()
}

// adminCaching is keptFor, but for a worker: its policy is that of its own answer, which follows the
// settings.
func adminCaching(r *http.Request, name string) string {
	if r.Header.Get("Sec-Fetch-Dest") == "worker" {
		return "no-cache"
	}
	return keptFor(name)
}

// HasIndex reports whether the files hold a built front, the admin or a project's.
func HasIndex(files fs.FS) bool {
	return isFile(files, indexFile)
}

func (s *server) serveAdmin(w http.ResponseWriter, r *http.Request) {
	name, found := fileFor(s.admin, strings.TrimPrefix(r.URL.Path, adminPrefix))
	if !found {
		s.notFound(w, r)
		return
	}
	content, err := fs.ReadFile(s.admin, name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if name == indexFile {
		content = s.addressedIndex(content)
	}
	w.Header().Set("Cache-Control", adminCaching(r, name))
	w.Header().Set("Content-Security-Policy", adminPolicy(s.signIn, s.mapOrigin()))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
}

// addressedIndex writes the relative addresses of the admin's index under its own, the pages of its
// router being nested.
func (s *server) addressedIndex(index []byte) []byte {
	index = bytes.ReplaceAll(index, []byte(`"./`), []byte(`"`+s.base+adminPrefix))
	const homeMeta = `<meta name="amer-app-home" content="`
	return bytes.Replace(index, []byte(homeMeta+`"`), []byte(homeMeta+html.EscapeString(s.appHomePath)+`"`), 1)
}
