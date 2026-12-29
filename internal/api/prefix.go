package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"strings"
)

var basePath = regexp.MustCompile(`^(/[a-z0-9-]+)*$`)

// CheckBasePath refuses what cannot be the prefix of the addresses of Amer; "" is none.
func CheckBasePath(base string) error {
	if !basePath.MatchString(base) {
		return fmt.Errorf("base path %q: none, or elements of a-z, 0-9 and - each after a /, as /tools/amer", base)
	}
	return nil
}

// cutBase takes the prefix off a path, false when the path is not under it.
func cutBase(address, base string) (string, bool) {
	rest, ok := strings.CutPrefix(address, base)
	return rest, ok && (rest == "" || rest[0] == '/')
}

type askedKey struct{}

// under gives own the requests under the prefix, which it takes off, and project the others.
func (s *server) under(own, project http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rest, ok := cutBase(r.URL.Path, s.base); ok {
			own.ServeHTTP(w, s.withoutBase(r, rest, s.base))
			return
		}
		project.ServeHTTP(w, r)
	})
}

// withoutBase is the request as the routes are written, the path asked being kept for the log.
func (s *server) withoutBase(r *http.Request, rest, base string) *http.Request {
	inner := r.WithContext(context.WithValue(r.Context(), askedKey{}, askedPath(r)))
	address := *r.URL
	address.Path = cmp.Or(rest, "/")
	if address.RawPath != "" {
		raw, ok := cutBase(address.RawPath, base)
		// Nothing answers to a prefix written with escapes.
		if !ok {
			address.Path, raw = "/", ""
		}
		address.RawPath = raw
	}
	inner.URL = &address
	return inner
}

// askedPath is the path of the request as it was asked, prefix included.
func askedPath(r *http.Request) string {
	if asked, ok := r.Context().Value(askedKey{}).(string); ok {
		return asked
	}
	return r.URL.Path
}

// keptUnder keeps under the prefix the redirect net/http would make of a path written another way.
func (s *server) keptUnder(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		written := r.URL.EscapedPath()
		if clean := cleanPath(written); clean != written && r.Method != http.MethodConnect {
			s.redirectUnder(w, r, clean)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// redirectUnder sends to a path of Amer, written without the prefix nor the name of the API.
func (s *server) redirectUnder(w http.ResponseWriter, r *http.Request, to string) {
	target := s.base
	if name := apiOf(r); name != "" {
		target += "/" + name
	}
	target += to
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusTemporaryRedirect)
}

// cleanPath is the path net/http redirects to.
func cleanPath(written string) string {
	clean := path.Clean("/" + written)
	if strings.HasSuffix(written, "/") && clean != "/" {
		clean += "/"
	}
	return clean
}
