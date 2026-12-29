package api

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// contentPattern is the route of the contents of the files, which are not counted.
const contentPattern = http.MethodGet + " /api/files/{id}"

// limitGuard refuses the requests an address makes beyond its rate, before anyone is asked who
// sends them.
func (s *server) limitGuard(routes, functions *http.ServeMux, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.counted(r, routes, functions) {
			if wait, ok := s.limits.Request(s.limits.Visitor(r)); !ok {
				s.failLimited(w, r, wait)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// counted reports what may cost: the API, the functions with an address, the pages whose head the
// project gives, and the opening of /ws.
func (s *server) counted(r *http.Request, routes, functions *http.ServeMux) bool {
	switch {
	case r.URL.Path == "/ws":
		return true
	case strings.HasPrefix(r.URL.Path, "/api/"):
		_, pattern := routes.Handler(r)
		return pattern != contentPattern
	default:
		_, pattern := functions.Handler(r)
		return pattern != "" || s.front != nil && s.front.isPage(r)
	}
}

// failLimited refuses with the seconds to wait, 1 at least.
func (s *server) failLimited(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	s.fail(w, r, errTooManyRequests)
}
