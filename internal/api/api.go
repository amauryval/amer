// Package api serves the HTTP API and the admin of an instance.
package api

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/amauryval/amer/internal/store"
)

const maxBodyBytes = 10 << 20

// State reports the state of the storage.
type State interface {
	Status(ctx context.Context) (store.Status, error)
}

// Config is what the handler is built from.
type Config struct {
	State     State
	Functions map[string]Function
	Admin     fs.FS
	GuardHost bool
	Logger    *slog.Logger
}

type server struct {
	state     State
	functions map[string]Function
	admin     fs.FS
	logger    *slog.Logger
}

// New builds the handler of the API and of the admin, behind its guards.
func New(config Config) http.Handler {
	s := &server{
		state:     config.State,
		functions: config.Functions,
		admin:     config.Admin,
		logger:    config.Logger,
	}
	handler := s.originGuard(limitBody(s.mux()))
	if config.GuardHost {
		handler = s.hostGuard(handler)
	}
	return secureHeaders(handler)
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "same-origin")
		header.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}
