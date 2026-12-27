package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/store"
)

// Route is one served route of the API.
type Route struct {
	Method  string
	Pattern string
	handle  http.HandlerFunc
}

// Routes lists the served routes of the API.
func Routes() []Route {
	return (&server{}).routes()
}

func (s *server) routes() []Route {
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/version", handle: s.version},
		{Method: http.MethodGet, Pattern: "/api/status", handle: s.status},
		{Method: http.MethodPost, Pattern: "/api/rpc/{name}", handle: s.call},
	}
}

func (s *server) mux() *http.ServeMux {
	mux := http.NewServeMux()
	for _, route := range s.routes() {
		s.register(mux, route)
	}
	s.register(mux, Route{Method: http.MethodGet, Pattern: adminPrefix, handle: s.serveAdmin})
	mux.HandleFunc("/api/", s.notFound)
	mux.HandleFunc("/", s.notFound)
	return mux
}

func (s *server) register(mux *http.ServeMux, route Route) {
	allow := route.Method
	if route.Method == http.MethodGet {
		allow += ", " + http.MethodHead
	}
	mux.HandleFunc(route.Method+" "+route.Pattern, route.handle)
	mux.HandleFunc(route.Pattern, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		s.fail(w, r, errMethodNotAllowed)
	})
}

func (s *server) notFound(w http.ResponseWriter, r *http.Request) {
	s.fail(w, r, store.ErrNotFound)
}
