package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
)

type apiKey struct{}

// apiOf is the named API a request is made to, "" for the main one.
func apiOf(r *http.Request) string {
	name, _ := r.Context().Value(apiKey{}).(string)
	return name
}

// ofAPI has /shop/api and /shop/ws be /api and /ws of the named API shop, as the schema in place
// tells; the rest of /shop/ is left as asked.
func (s *server) ofAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name, rest, ok := s.namedPath(r.URL.Path); ok {
			r = s.withoutBase(r, rest, "/"+name)
			r = r.WithContext(context.WithValue(r.Context(), apiKey{}, name))
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) namedPath(path string) (name, rest string, ok bool) {
	name, rest, found := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	second, _, _ := strings.Cut(rest, "/")
	if !found || name == "" || second != "api" && second != "ws" {
		return "", "", false
	}
	current, _ := s.schema.Current()
	_, known := current.History(name)
	return name, "/" + rest, known
}

// byAPI gives own the requests of the main API, and the routes of the named ones theirs.
func (s *server) byAPI(own http.Handler) http.Handler {
	named := s.keptUnder(s.namedMux())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if apiOf(r) != "" {
			named.ServeHTTP(w, r)
			return
		}
		own.ServeHTTP(w, r)
	})
}

// namedMux routes what a named API serves: the records, the batch, the tiles, the exports, its
// description and real time.
func (s *server) namedMux() *http.ServeMux {
	mux := http.NewServeMux()
	s.register(mux, slices.Concat(s.recordRoutes(), s.tileRoutesUnder("/api"), s.exportRoutesUnder("/api"), []Route{
		{Method: http.MethodGet, Pattern: "/api/openapi.json", Access: AccessAdmin, handle: s.versionOpenAPI},
		{Method: http.MethodGet, Pattern: "/ws", Access: AccessRules, handle: s.follow}}))
	mux.HandleFunc("/api/", s.versioned())
	for _, pattern := range []string{"/api", "/ws/", "/"} {
		mux.HandleFunc(pattern, s.notFound)
	}
	return mux
}
