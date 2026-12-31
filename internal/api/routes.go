package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/store"
)

// Route is one served route of the API.
type Route struct {
	Method  string
	Pattern string
	Access  Access
	// Records marks the routes of the tables, which the instance describes and swag does not.
	Records bool
	handle  http.HandlerFunc
	// upload marks a route whose body is a content, of the largest size allowed, not maxBodyBytes.
	upload bool
	// sharesAddress marks a fixed address a wildcard one covers, which answers its other methods.
	sharesAddress bool
}

// Routes lists the served routes of the API, and /ws.
func Routes() []Route {
	return (&server{}).routes()
}

func (s *server) routes() []Route {
	get, post := http.MethodGet, http.MethodPost
	return append(slices.Concat(s.recordRoutes(), s.fileRoutes(), s.schemaRoutes(), s.jobRoutes(),
		s.archiveRoutes(), s.settingsRoutes(), s.diagramRoutes(), s.migrationRoutes(),
		s.versionRoutes(), s.tileRoutesUnder("/api"), s.measureRoutes(), s.dataFileRoutes(),
		s.tableCopyRoutes(), s.exportRoutesUnder("/api")), []Route{
		{Method: get, Pattern: "/ws", Access: AccessRules, handle: s.follow},
		{Method: get, Pattern: "/api/version", Access: AccessPublic, handle: s.version},
		{Method: get, Pattern: "/api/status", Access: AccessAdmin, handle: s.status},
		{Method: get, Pattern: "/api/openapi.json", Access: AccessAdmin, handle: s.openAPI},
		{Method: post, Pattern: "/api/rpc/{name}", Access: AccessRules, handle: s.call},
		{Method: get, Pattern: "/api/auth/config", Access: AccessPublic, handle: s.authConfig},
		{Method: get, Pattern: "/api/auth/session", Access: AccessPublic, handle: s.authSession},
		{Method: get, Pattern: "/api/auth/login", Access: AccessPublic, handle: s.authLogin},
		{Method: get, Pattern: "/api/auth/callback", Access: AccessPublic, handle: s.authCallback},
		{Method: post, Pattern: "/api/auth/logout", Access: AccessPublic, handle: s.authLogout},
		{Method: get, Pattern: "/api/auth/signed-out", Access: AccessPublic, handle: s.authSignedOut},
	}...)
}

func (s *server) recordRoutes() []Route {
	return s.recordRoutesUnder("/api")
}

// recordRoutesUnder are the routes of the records, those of /api or of its versions.
func (s *server) recordRoutesUnder(base string) []Route {
	get, post := http.MethodGet, http.MethodPost
	table, record := base+"/table/{table}", base+"/table/{table}/{id}"
	routes := []Route{
		{Method: get, Pattern: table, Access: AccessRules, handle: s.listRecords},
		{Method: post, Pattern: table, Access: AccessRules, handle: s.signedIn(s.createRecord)},
		{Method: get, Pattern: record, Access: AccessRules, handle: s.findRecord},
		{Method: http.MethodPatch, Pattern: record, Access: AccessRules, handle: s.signedIn(s.updateRecord)},
		{Method: http.MethodDelete, Pattern: record, Access: AccessRules, handle: s.signedIn(s.deleteRecord)},
		{Method: post, Pattern: base + "/batch", Access: AccessRules, handle: s.signedIn(s.batch)},
	}
	for i := range routes {
		routes[i].Records = true
	}
	return routes
}

// ownMux routes what is Amer's but the root, which is the project's without a prefix.
func (s *server) ownMux() *http.ServeMux {
	mux := http.NewServeMux()
	admin := Route{Method: http.MethodGet, Pattern: adminPrefix, Access: AccessPublic, handle: s.serveAdmin}
	s.register(mux, append(s.routes(), admin))
	mux.HandleFunc("/api/", s.versioned())
	mux.HandleFunc("/ws/", s.notFound)
	return mux
}

// register serves the routes, and refuses on each pattern the methods none of them takes.
func (s *server) register(mux *http.ServeMux, routes []Route) {
	allowed := map[string][]string{}
	for _, route := range routes {
		mux.HandleFunc(route.Method+" "+route.Pattern, s.bounded(route))
		if route.sharesAddress {
			continue
		}
		allowed[route.Pattern] = append(allowed[route.Pattern], route.Method)
		if route.Method == http.MethodGet {
			allowed[route.Pattern] = append(allowed[route.Pattern], http.MethodHead)
		}
	}
	for pattern, methods := range allowed {
		s.refuseOtherMethods(mux, pattern, strings.Join(methods, ", "))
	}
}

// bounded guards a route, the limit of an upload being the one in place when it is asked.
func (s *server) bounded(route Route) http.HandlerFunc {
	guarded := s.guard(route)
	if !route.upload {
		return limitBody(maxBodyBytes, guarded)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		limitBody(s.maxFileBytes(), guarded)(w, r)
	}
}

func (s *server) refuseOtherMethods(mux *http.ServeMux, pattern, allow string) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		s.fail(w, r, errMethodNotAllowed)
	})
}

func (s *server) notFound(w http.ResponseWriter, r *http.Request) {
	s.fail(w, r, store.ErrNotFound)
}
