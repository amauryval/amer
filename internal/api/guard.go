package api

import (
	"net"
	"net/http"
	"strings"
)

// IsLoopback reports whether a host name, without port, designates the machine itself.
func IsLoopback(name string) bool {
	return strings.EqualFold(name, "localhost") || net.ParseIP(name).IsLoopback()
}

func hostName(host string) string {
	if name, _, err := net.SplitHostPort(host); err == nil {
		return name
	}
	if inner, ok := strings.CutPrefix(host, "["); ok {
		return strings.TrimSuffix(inner, "]")
	}
	return host
}

func (s *server) hostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsLoopback(hostName(r.Host)) {
			s.fail(w, r, errHostRefused)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) originGuard(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, errOriginRefused)
	}))
	return protection.Handler(next)
}
