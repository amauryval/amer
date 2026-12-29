// Package api serves the HTTP API and the admin of an instance.
package api

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/amauryval/amer/internal/limits"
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
	// MaxFileBytes is the largest content sent, asked at each; the other requests keep 10 MiB.
	MaxFileBytes func() int64
	// Room holds the room of a content until release is called, and refuses one that would leave the
	// disk too little; nil refuses none.
	Room     func(size int64) (release func(), err error)
	Settings Settings
	Diagram  Diagram
	// Migrations tells and gathers the migrations of the project.
	Migrations Migrations
	Versions   Versions
	// Limits counts what each visitor asks, nil for a guard without a rate.
	Limits *limits.Guard
	// Front is the front of the project, served at the root, nil without one.
	Front fs.FS
	// Pages give the head of the front's pages, by path.
	Pages map[string]PageFunc
	// PublicOrigin is the scheme and host the instance is reached at, "" when unknown.
	PublicOrigin string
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

	maxFileBytes func() int64
	room         func(size int64) (release func(), err error)
	settings     Settings
	diagram      Diagram
	migrations   Migrations
	versions     Versions
	limits       *limits.Guard
	front        *front
}

// New builds the handler of the API and of the admin, behind its guards.
func New(config Config) http.Handler {
	if config.Limits == nil {
		config.Limits = limits.NewGuard(limits.Config{Logger: config.Logger})
	}
	if config.Room == nil {
		config.Room = func(int64) (func(), error) { return func() {}, nil }
	}
	s := &server{
		room:         config.Room,
		settings:     config.Settings,
		diagram:      config.Diagram,
		migrations:   config.Migrations,
		versions:     config.Versions,
		limits:       config.Limits,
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
	functions := s.functionMux()
	if config.Front != nil {
		s.front = newFront(config.Front, config.PublicOrigin)
		s.routePages(config.Pages)
	}
	routes := s.mux(functions)
	handler := s.limitGuard(routes, functions, s.originGuard(s.withCaller(routes)))
	if config.GuardHost {
		handler = s.hostGuard(handler)
	}
	return secureHeaders(s.announceDeprecation(handler))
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
