package api

import (
	"net/http"
	"strings"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/versions"
)

// pathAPI is the segment of a route naming a version of the API; the routes of /api have none.
const pathAPI = "api"

// versioned serves the routes of the versions of the API, under /api/v<n>. A wildcard segment
// cannot sit beside /api/table in one mux, so they have their own, behind /api/.
func (s *server) versioned() http.HandlerFunc {
	mux := http.NewServeMux()
	base := "/api/{" + pathAPI + "}"
	s.register(mux, append(s.recordRoutesUnder(base), Route{Method: http.MethodGet,
		Pattern: base + "/openapi.json", Access: AccessAdmin, handle: s.versionOpenAPI}))
	mux.HandleFunc("/", s.notFound)
	return func(w http.ResponseWriter, r *http.Request) {
		name, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
		if !s.answersVersion(name) {
			s.notFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	}
}

// answersVersion reports whether the version of that name is served, the current one or a frozen one
// on, noting its use when it is.
func (s *server) answersVersion(name string) bool {
	current, _ := s.schema.Current()
	version, _ := current.Named(name)
	if version.On {
		s.versions.UsedVersion(name)
	}
	return version.On
}

// recordsOf reads the records by the names of the route asked.
func (s *server) recordsOf(r *http.Request) Records {
	if name := r.PathValue(pathAPI); name != "" {
		return s.versionAccess(name)
	}
	return s.records
}

// writesOf writes the records by the names of the route asked.
func (s *server) writesOf(r *http.Request) Writes {
	if name := r.PathValue(pathAPI); name != "" {
		return s.versionAccess(name)
	}
	return s.writes
}

func (s *server) versionAccess(name string) versions.Access {
	return versions.Access{Version: name, Source: s.schema, Records: s.records, Writes: s.writes}
}

// versionOpenAPI describes a version of the API, its path being no fixed one for swag.
func (s *server) versionOpenAPI(w http.ResponseWriter, r *http.Request) {
	current, at := s.schema.Current()
	name := r.PathValue(pathAPI)
	version, _ := current.Named(name)
	contract, known := current.Contract(name)
	if !known || !version.On {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	described, err := gen.VersionOpenAPI(contract, name, s.base, at, s.addresses())
	s.answerDescription(w, r, described, err)
}
