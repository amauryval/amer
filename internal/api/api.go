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

// State reports the state of the storage and what its schema opens.
type State interface {
	Status(ctx context.Context) (store.Status, error)
	PublicFunctions() []string
}

// Config is what the handler is built from.
type Config struct {
	State     State
	Records   Records
	Writes    Writes
	Schema    Schema
	Functions map[string]Function
	SignIn    SignIn
	Admin     fs.FS
	GuardHost bool
	Logger    *slog.Logger
}

type server struct {
	state     State
	records   Records
	writes    Writes
	schema    Schema
	functions map[string]Function
	signIn    SignIn
	admin     fs.FS
	policy    string
	logger    *slog.Logger
}

// New builds the handler of the API and of the admin, behind its guards.
func New(config Config) http.Handler {
	s := &server{
		state:     config.State,
		records:   config.Records,
		writes:    config.Writes,
		schema:    config.Schema,
		functions: config.Functions,
		signIn:    config.SignIn,
		admin:     config.Admin,
		policy:    adminPolicy(config.SignIn),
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
