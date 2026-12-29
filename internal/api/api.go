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
	State    State
	Records  Records
	Writes   Writes
	Files    Files
	Contents Contents
	// MaxFileBytes is the largest content sent; the other requests keep 10 MiB.
	MaxFileBytes int64
	Schema       Schema
	Jobs         Jobs
	Archives     Archives
	Functions    map[string]Function
	SignIn       SignIn
	Hub          Hub
	Admin        fs.FS
	GuardHost    bool
	Logger       *slog.Logger
}

type server struct {
	state     State
	records   Records
	writes    Writes
	files     Files
	contents  Contents
	schema    Schema
	jobs      Jobs
	archives  Archives
	functions map[string]Function
	signIn    SignIn
	hub       Hub
	origins   *http.CrossOriginProtection
	admin     fs.FS
	policy    string
	logger    *slog.Logger

	maxFileBytes int64
}

// New builds the handler of the API and of the admin, behind its guards.
func New(config Config) http.Handler {
	s := &server{
		files:        config.Files,
		contents:     config.Contents,
		maxFileBytes: config.MaxFileBytes,
		state:        config.State,
		records:      config.Records,
		writes:       config.Writes,
		schema:       config.Schema,
		jobs:         config.Jobs,
		archives:     config.Archives,
		functions:    config.Functions,
		signIn:       config.SignIn,
		hub:          config.Hub,
		origins:      http.NewCrossOriginProtection(),
		admin:        config.Admin,
		policy:       adminPolicy(config.SignIn),
		logger:       config.Logger,
	}
	handler := s.originGuard(s.withCaller(s.mux()))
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

// limitBody refuses to read more of a body than limit.
func limitBody(limit int64, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next(w, r)
	}
}
