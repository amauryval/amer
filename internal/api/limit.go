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

// countedOwn reports what of Amer's may cost: the API but the contents, and the opening of /ws.
func (s *server) countedOwn(routes *http.ServeMux, r *http.Request) bool {
	if !isAPI(r.URL.Path) {
		return false
	}
	if apiOf(r) != "" {
		return true
	}
	_, pattern := routes.Handler(r)
	return pattern != contentPattern
}

// countedProject reports what of the project's may cost: the functions with an address and the
// pages whose head it gives.
func (s *server) countedProject(functions *http.ServeMux, r *http.Request) bool {
	_, pattern := functions.Handler(r)
	return pattern != "" || s.front != nil && s.front.isPage(r)
}

// failLimited refuses with the seconds to wait, 1 at least.
func (s *server) failLimited(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	s.fail(w, r, errTooManyRequests)
}
