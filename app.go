package amer

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/store"
)

const (
	defaultHost        = "127.0.0.1"
	defaultMaxFileSize = 50
	mebibyte           = 1 << 20
)

// Options holds what an instance is started with. Host "" is 127.0.0.1, Port 0 a free port and a
// nil Logger slog.Default(). Auth is needed by Run alone. MaxFileSize is the largest file sent, in
// MiB, 0 being 50.
type Options struct {
	WorkDir     string
	Host        string
	Port        int
	Auth        Auth
	Logger      *slog.Logger
	MaxFileSize int
	Archives    Archives
}

func (o Options) maxFileBytes() (int64, error) {
	size := int64(cmp.Or(o.MaxFileSize, defaultMaxFileSize))
	if size < 1 || size > math.MaxInt64/mebibyte {
		return 0, fmt.Errorf("MaxFileSize %d: not a size in MiB", o.MaxFileSize)
	}
	return size * mebibyte, nil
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
	options Options
	storage atomic.Pointer[store.Store]
	hub     atomic.Pointer[realtime.Hub] // nil while the instance does not run
	// scheduler is nil before the instance runs.
	scheduler atomic.Pointer[jobs.Scheduler]

	mu        sync.Mutex
	started   bool
	faults    []error
	functions map[string]api.Function
	channels  map[string]realtime.Channel
	addresses *http.ServeMux // those taken, to refuse the ones that conflict
	jobs      map[string]jobs.Job
	hooks     []Hook
	series    []store.Series
}

// New creates an instance; nothing is opened before Run.
func New(options Options) *App {
	if options.Host == "" {
		options.Host = defaultHost
	}
	if options.Logger == nil {
		options.Logger = slog.Default()
	}
	return &App{options: options, functions: map[string]api.Function{},
		channels: map[string]realtime.Channel{}, jobs: map[string]jobs.Job{}, addresses: http.NewServeMux()}
}
