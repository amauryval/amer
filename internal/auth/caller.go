package auth

import "net/http"

// Caller is who a request comes from.
type Caller int

// The callers a request may come from.
const (
	Visitor       Caller = iota // signed out
	Administrator               // signed in with the administrator's role
	Stranger                    // signed in without it
	Unavailable                 // the provider cannot be asked
)

// Caller tells who sends the request. A session renewed meanwhile is written to w.
func (s *SignIn) Caller(w http.ResponseWriter, r *http.Request) Caller {
	if r.Header.Get("Cookie") == "" {
		return Visitor
	}
	verdict := &verdictWriter{header: w.Header()}
	admitted := false
	s.require(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { admitted = true })).ServeHTTP(verdict, r)
	w.Header().Del("Content-Type")
	w.Header().Del("WWW-Authenticate")
	switch {
	case admitted:
		return Administrator
	case verdict.status == http.StatusUnauthorized:
		return Visitor
	case verdict.status == http.StatusForbidden:
		return Stranger
	default:
		return Unavailable
	}
}

// verdictWriter keeps the status of a refusal and drops its body, sharing the real headers.
type verdictWriter struct {
	header http.Header
	status int
}

func (w *verdictWriter) Header() http.Header { return w.header }

func (w *verdictWriter) WriteHeader(status int) { w.status = status }

func (w *verdictWriter) Write(content []byte) (int, error) { return len(content), nil }
