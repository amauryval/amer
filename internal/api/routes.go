package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/store"
)

// Route is one served route of the API.
type Route struct {
	Method  string
	Pattern string
	Access  Access
	handle  http.HandlerFunc
	opened  func(*http.Request) bool // opens an admin route to anyone, for this request
}

// Routes lists the served routes of the API.
func Routes() []Route {
	return (&server{}).routes()
}

func (s *server) routes() []Route {
	get, post := http.MethodGet, http.MethodPost
	return []Route{
		{Method: get, Pattern: "/api/version", Access: AccessPublic, handle: s.version},
		{Method: get, Pattern: "/api/status", Access: AccessAdmin, handle: s.status},
		{Method: get, Pattern: "/api/t/{table}", Access: AccessRules, handle: s.listRecords},
		{Method: get, Pattern: "/api/t/{table}/{id}", Access: AccessRules, handle: s.findRecord},
		{Method: post, Pattern: "/api/rpc/{name}", Access: AccessAdmin, handle: s.call, opened: s.publicFunction},
		{Method: get, Pattern: "/api/auth/config", Access: AccessPublic, handle: s.authConfig},
		{Method: get, Pattern: "/api/auth/session", Access: AccessPublic, handle: s.authSession},
		{Method: get, Pattern: "/api/auth/login", Access: AccessPublic, handle: s.authLogin},
		{Method: get, Pattern: "/api/auth/callback", Access: AccessPublic, handle: s.authCallback},
		{Method: post, Pattern: "/api/auth/logout", Access: AccessPublic, handle: s.authLogout},
	}
}

func (s *server) mux() *http.ServeMux {
	mux := http.NewServeMux()
	for _, route := range s.routes() {
		s.register(mux, route)
	}
	s.register(mux, Route{Method: http.MethodGet, Pattern: adminPrefix, Access: AccessPublic, handle: s.serveAdmin})
	mux.HandleFunc("/api/", s.notFound)
	mux.HandleFunc("/", s.notFound)
	return mux
}

func (s *server) register(mux *http.ServeMux, route Route) {
	allow := route.Method
	if route.Method == http.MethodGet {
		allow += ", " + http.MethodHead
	}
	mux.HandleFunc(route.Method+" "+route.Pattern, s.guard(route))
	mux.HandleFunc(route.Pattern, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		s.fail(w, r, errMethodNotAllowed)
	})
}

func (s *server) notFound(w http.ResponseWriter, r *http.Request) {
	s.fail(w, r, store.ErrNotFound)
}
