package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

const headerDeprecation = "Deprecation"

// announceDeprecation has every answer of a deprecated version that is on say since when (RFC 9745),
// the refusals made before its routes included.
func (s *server) announceDeprecation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name := versionAsked(r); name != "" {
			current, _ := s.schema.Current()
			if version, on := current.ServedVersion(name); on && version.DeprecatedAt != nil {
				w.Header().Set(headerDeprecation, "@"+strconv.FormatInt(version.DeprecatedAt.Unix(), 10))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// versionAsked is the name of the version of the API a request is made to, "" for none.
func versionAsked(r *http.Request) string {
	var name string
	if r.URL.Path == "/ws" {
		name = r.URL.Query().Get(paramAPIVersion)
	} else if rest, ok := strings.CutPrefix(r.URL.Path, "/api/"); ok {
		name, _, _ = strings.Cut(rest, "/")
	}
	if _, named := schema.VersionNumber(name); !named {
		return ""
	}
	return name
}
