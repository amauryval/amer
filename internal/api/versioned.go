package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/versions"
)

// pathVersion is the segment of a route naming a version of an API.
const pathVersion = "v"

// versioned serves the routes of the versions of an API, under /api/v<n>. A wildcard segment
// cannot sit beside /api/table in one mux, so they have their own, behind /api/.
func (s *server) versioned() http.HandlerFunc {
	mux := http.NewServeMux()
	base := "/api/{" + pathVersion + "}"
	s.register(mux, slices.Concat(s.recordRoutesUnder(base), s.tileRoutesUnder(base), s.exportRoutesUnder(base), []Route{
		{Method: http.MethodGet, Pattern: base + "/openapi.json", Access: AccessAdmin, handle: s.versionOpenAPI}}))
	mux.HandleFunc("/", s.notFound)
	return func(w http.ResponseWriter, r *http.Request) {
		name, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
		if name == "" || !s.answersVersion(apiOf(r), name) {
			s.notFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	}
}

// answersVersion reports whether a version of an API is served, "" being its current one, noting
// its use when it is.
func (s *server) answersVersion(api, name string) bool {
	current, _ := s.schema.Current()
	version, _ := current.Named(api, name)
	if version.On {
		s.versions.UsedVersion(api, version.Name)
	}
	return version.On
}

// lifted reports a request outside what the main API allows: the administrator's, asked as such at
// /api without a number. Who may ask as administrator is readsAs's to tell.
func lifted(r *http.Request, as []string) bool {
	return apiOf(r) == "" && r.PathValue(pathVersion) == "" && slices.Contains(as, rules.AsAdmin)
}

// recordsOf reads the records by the names of the route asked, within what its API allows.
func (s *server) recordsOf(r *http.Request, as []string) Records {
	if lifted(r, as) {
		return s.records
	}
	return s.versionAccess(apiOf(r), r.PathValue(pathVersion))
}

// writesOf writes the records by the names of the route asked, within what its API allows.
func (s *server) writesOf(r *http.Request, as []string) Writes {
	if lifted(r, as) {
		return s.writes
	}
	return s.versionAccess(apiOf(r), r.PathValue(pathVersion))
}

// versionAccess is that of a version of an API. The use of a named one under no number is noted
// here; that of /api, which the administration reads, is not.
func (s *server) versionAccess(api, version string) versions.Access {
	if api != "" && version == "" {
		s.answersVersion(api, "")
	}
	return versions.Access{API: api, Version: version, Source: s.schema, Records: s.records, Writes: s.writes,
		Tiles: s.tileSources, Exports: s.exports}
}

// versionOpenAPI describes a version of an API, its path being no fixed one for swag.
func (s *server) versionOpenAPI(w http.ResponseWriter, r *http.Request) {
	current, at := s.schema.Current()
	api, name := apiOf(r), r.PathValue(pathVersion)
	version, _ := current.Named(api, name)
	contract, known := current.Contract(api, name)
	if !known || !version.On {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	ref := name
	if api != "" {
		ref = strings.TrimSuffix(schema.QualifiedName(api, name), "/")
	}
	described, err := gen.VersionOpenAPI(contract, ref, s.base, at, s.addresses())
	s.answerDescription(w, r, described, err)
}

// allowedMethods are those of the address asked that the operations of a table allow.
func allowedMethods(r *http.Request, allows []string) string {
	methods := map[string]string{schema.OpRead: http.MethodGet + ", " + http.MethodHead}
	if r.PathValue("id") == "" {
		methods[schema.OpCreate] = http.MethodPost
	} else {
		methods[schema.OpUpdate], methods[schema.OpDelete] = http.MethodPatch, http.MethodDelete
	}
	var allowed []string
	for _, operation := range allows {
		if method, ok := methods[operation]; ok {
			allowed = append(allowed, method)
		}
	}
	return strings.Join(allowed, ", ")
}
