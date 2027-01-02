package amer

import (
	"io/fs"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/amauryval/amer/internal/analysis"
	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/env"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/limits"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/store"
)

// Options holds what an instance is started with. Host "" is 127.0.0.1, Port 0 a free port and a
// nil Logger slog.Default(). Auth is needed by Run alone. TrustedProxies are the addresses or ranges
// of the proxies in front, and Front the built front served at the root, nil for none. Migrations are
// those of the project, nil for none.
type Options struct {
	WorkDir        string
	Host           string
	Port           int
	Auth           Auth
	Logger         *slog.Logger
	Archives       Archives
	TrustedProxies []string
	Front          fs.FS
	Migrations     fs.FS
	// WriteMigrations is a directory, for development: the migrations are read there and each change of
	// the tables is written there. Migrations is then ignored.
	WriteMigrations string
	// Demo loads the demonstration at the start on an instance without tables.
	Demo bool
	// BasePath is the prefix the addresses of Amer are under, "/amer" or "/tools/amer": its API,
	// /ws and the admin. What is outside is the project's. "" is none.
	BasePath string
	// AppHomePath is the same-origin path to the project's home. An empty path hides the link.
	AppHomePath string
}

// Auth is how the administrator signs in: an OIDC provider, or the simulated sign-in of a binary
// built with the tag authdemo.
type Auth = auth.Settings

// AuthFromEnv reads the sign-in's settings from the AUTH_ variables, those the ready binary takes.
func AuthFromEnv() (Auth, error) {
	return auth.FromEnv()
}

// App is one instance: what a project registers on it, then its storage once running.
type App struct {
	options     Options
	storage     atomic.Pointer[store.Store]
	sharedFiles atomic.Pointer[http.Handler]
	hub         atomic.Pointer[realtime.Hub] // nil while the instance does not run
	// scheduler is nil before the instance runs.
	scheduler atomic.Pointer[jobs.Scheduler]
	analyzer  atomic.Pointer[analysis.Analyzer] // nil before the instance runs

	mu           sync.Mutex
	started      bool
	faults       []error
	functions    map[string]api.Function
	channels     map[string]realtime.Channel
	addresses    *http.ServeMux // those taken, to refuse the ones that conflict
	jobs         map[string]jobs.Job
	hooks        []Hook
	series       []store.Series
	pages        map[string]api.PageFunc
	privatePages map[string]bool
	// proxies are Options.TrustedProxies, read once by Run.
	proxies limits.Proxies
	// freeSpace reads the room left on the disk, nil for that of the system.
	freeSpace disk.Reading
	roomOnce  sync.Once
	room      *disk.Room
}

// New creates an instance; nothing is opened before Run.
func New(options Options) *App {
	if options.Host == "" {
		options.Host = env.DefaultHost
	}
	if options.Logger == nil {
		options.Logger = slog.Default()
	}
	return &App{options: options, functions: map[string]api.Function{},
		channels: map[string]realtime.Channel{}, jobs: map[string]jobs.Job{}, pages: map[string]api.PageFunc{},
		addresses: http.NewServeMux()}
}
