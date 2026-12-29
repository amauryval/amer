package api

import (
	"bytes"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

const adminPrefix = "/_/"

// adminPolicy lets the admin load its own files alone, its style sheet holding images as data, and
// send a form to itself and, for the logout, on to the provider.
func adminPolicy(signIn SignIn) string {
	formAction := "'self'"
	if signIn.ProviderOrigin() != "" {
		formAction += " " + signIn.ProviderOrigin()
	}
	return "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; " +
		"form-action " + formAction + "; frame-ancestors 'none'"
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
	w.Header().Set("Cache-Control", keptFor(name))
	w.Header().Set("Content-Security-Policy", s.policy)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
}

// addressedIndex writes the relative addresses of the admin's index under its own, the pages of its
// router being nested.
func (s *server) addressedIndex(index []byte) []byte {
	return bytes.ReplaceAll(index, []byte(`"./`), []byte(`"`+s.base+adminPrefix))
}
