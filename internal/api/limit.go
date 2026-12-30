package api

import (
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// uncounted are the routes a page asks by the dozen, which are not counted: the contents of the files.
var uncounted = []string{http.MethodGet + " /api/files/{id}"}

// limitGuard refuses the requests an address makes beyond its rate, before anyone is asked who
// sends them.
func (s *server) limitGuard(counted func(*http.Request) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if counted(r) {
			if wait, ok := s.limits.Request(s.limits.Visitor(r)); !ok {
				s.failLimited(w, r, wait)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// isAPI reports a path of the API or the opening of /ws.
func isAPI(path string) bool {
	return path == "/ws" || strings.HasPrefix(path, "/api/")
}

// countedOwn reports what of Amer's may cost: the API but the uncounted routes and the tiles, which
// have their own limit, and the opening of /ws.
func (s *server) countedOwn(routes *http.ServeMux, r *http.Request) bool {
	if !isAPI(r.URL.Path) || s.isTiles(r) {
		return false
	}
	if apiOf(r) != "" {
		return true
	}
	_, pattern := routes.Handler(r)
	return !slices.Contains(uncounted, pattern)
}

// countedProject reports what of the project's may cost: the functions with an address and the
// pages whose head it gives.
func (s *server) countedProject(functions *http.ServeMux, r *http.Request) bool {
	_, pattern := functions.Handler(r)
	return pattern != "" || s.front != nil && s.front.isPage(r)
}

// tilePaths routes nothing: it matches the addresses of the tiles, under a version or not.
func tilePaths() *http.ServeMux {
	mux := http.NewServeMux()
	for _, base := range []string{"/api", "/api/{" + pathVersion + "}"} {
		for _, pattern := range []string{extentPattern, tilePattern} {
			mux.HandleFunc(http.MethodGet+" "+base+pattern, http.NotFound)
		}
	}
	for _, pattern := range []string{fileExtentPattern, fileTilePattern} {
		mux.HandleFunc(http.MethodGet+" "+pattern, http.NotFound)
	}
	return mux
}

// isTiles reports a request the tiles answer: under a version, one which is served.
func (s *server) isTiles(r *http.Request) bool {
	if _, pattern := s.tilePaths.Handler(r); pattern == "" {
		return false
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
	switch name {
	case "table":
		return true
	case "files":
		return apiOf(r) == ""
	}
	current, _ := s.schema.Current()
	version, _ := current.Named(apiOf(r), name)
	return version.On
}

// tileLimited counts a request of the tiles against their limit, the administrator's apart: who
// sends it is all that is asked of one beyond it.
func (s *server) tileLimited(handle http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if caller, err := identify(r); err != nil || !caller.Administrator {
			if wait, ok := s.limits.Tile(s.limits.Visitor(r)); !ok {
				s.failLimited(w, r, wait)
				return
			}
		}
		handle(w, r)
	}
}

// failLimited refuses with the seconds to wait, 1 at least.
func (s *server) failLimited(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	s.fail(w, r, errTooManyRequests)
}
