package amer

import (
	"io/fs"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/store"
)

const defaultHost = "127.0.0.1"

// Options holds what an instance is started with. Host "" is 127.0.0.1, Port 0 a free port and a
// nil Logger slog.Default(). The project's migrations are Migrations, read only, or MigrationsDir,
// where the changes of the schema are written. Auth is needed by Run alone.
type Options struct {
	WorkDir       string
	Migrations    fs.FS
	MigrationsDir string
	Host          string
	Port          int
	Auth          Auth
	Logger        *slog.Logger
}

// Auth is how the administrator signs in: an OIDC provider, or the simulated sign-in of a binary
// built with the tag authdemo.
type Auth = auth.Settings

// App is one instance: what a project registers on it, then its storage once running.
type App struct {
	options Options
	storage atomic.Pointer[store.Store]

	mu        sync.Mutex
	started   bool
	faults    []error
	functions map[string]api.Function
	hooks     []Hook
	series    []store.Series
}

// New creates an instance; nothing is opened before Run or Migrate.
func New(options Options) *App {
	if options.Host == "" {
		options.Host = defaultHost
	}
	if options.Logger == nil {
		options.Logger = slog.Default()
	}
	return &App{options: options, functions: map[string]api.Function{}}
}
