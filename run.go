package amer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/web"
)

const (
	stopTimeout       = 10 * time.Second
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 2 * time.Minute
)

// Run asks the sign-in provider, running without it while it does not answer, opens the storage and
// serves until ctx is done, then stops: no new connection, up to 10 s for the requests under way and
// the real time connections to close, then the storage closes.
func (a *App) Run(ctx context.Context) (err error) {
	if err := a.start(); err != nil {
		return err
	}
	maxFileBytes, err := a.options.maxFileBytes()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	signIn, err := auth.New(ctx, a.options.Auth, api.IsLoopback(a.options.Host), a.roleNames, a.options.Logger)
	if err != nil {
		return err
	}
	admin, err := a.adminFiles()
	if err != nil {
		return err
	}
	hub := realtime.New(a.currentSchema, a.channels)
	storage, err := a.open(ctx, a.options.WorkDir, hub)
	if err != nil {
		return err
	}
	a.hub.Store(hub)
	defer a.hub.Store(nil) // deferred first, so run last: a write still draining may send
	a.storage.Store(storage)
	defer func() { err = errors.Join(err, storage.Close()) }()
	current, _ := storage.Current()
	a.warnMissingFunctions(current.Functions)
	contents, stopSweeping, err := keepFiles(ctx, storage, a.options.WorkDir, a.options.Logger)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, stopSweeping()) }() // run before the storage closes
	scheduler, err := a.keepJobs(ctx, storage)
	if err != nil {
		return err
	}
	defer scheduler.Stop(stopTimeout) // run before the storage closes

	return a.serve(ctx, api.New(api.Config{
		State:        storage,
		Records:      storage,
		Writes:       storage,
		Files:        storage,
		Contents:     contents,
		Schema:       storage,
		Jobs:         scheduler,
		MaxFileBytes: maxFileBytes,
		Functions:    a.functions,
		SignIn:       signIn,
		Hub:          hub,
		Admin:        admin,
		GuardHost:    a.options.Auth.Demo,
		Logger:       a.options.Logger,
	}), hub)
}

// currentSchema is the schema in place, for who only asks while the storage is open.
func (a *App) currentSchema() *schema.Schema {
	current, _ := a.storage.Load().Current()
	return current
}

// roleNames are the roles the tables, functions and channels name, none while the storage is not open.
func (a *App) roleNames() []string {
	storage := a.storage.Load()
	if storage == nil {
		return nil
	}
	current, _ := storage.Current()
	var named []string
	for _, name := range slices.Sorted(maps.Keys(a.channels)) {
		named = append(named, a.channels[name].Roles...)
	}
	return current.RoleNames(named...)
}

func (a *App) warnMissingFunctions(opened map[string]schema.FunctionAccess) {
	for _, name := range slices.Sorted(maps.Keys(opened)) {
		if _, ok := a.functions[name]; !ok {
			a.options.Logger.Warn("The schema opens a function this binary does not have", "function", name)
		}
	}
}

func (a *App) adminFiles() (fs.FS, error) {
	files, err := web.Assets()
	if err != nil {
		return nil, fmt.Errorf("load the admin: %w", err)
	}
	if !api.HasAdmin(files) {
		a.options.Logger.Warn("This build holds no admin: /_/ answers 404")
	}
	return files, nil
}

func (a *App) serve(ctx context.Context, handler http.Handler, hub *realtime.Hub) error {
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", net.JoinHostPort(a.options.Host, strconv.Itoa(a.options.Port)))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(a.options.Logger.Handler(), slog.LevelError),
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	a.logListening(listener.Addr())

	select {
	case err := <-failed:
		stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
		defer cancel()
		hub.Close(stopping)
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		return a.stop(context.WithoutCancel(ctx), server, hub)
	}
}

func (a *App) logListening(address net.Addr) {
	port := a.options.Port
	if tcp, ok := address.(*net.TCPAddr); ok {
		port = tcp.Port
	}
	admin := "http://" + net.JoinHostPort(a.options.Host, strconv.Itoa(port)) + "/_/"
	a.options.Logger.Info("Listening", "address", address.String(), "admin", admin)
}

// stop closes the server and, beside it, the connections the server no longer knows of once upgraded.
func (a *App) stop(ctx context.Context, server *http.Server, hub *realtime.Hub) error {
	a.options.Logger.Info("Stopping")
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()
	var closing sync.WaitGroup
	defer closing.Wait()
	closing.Go(func() { hub.Close(ctx) })
	if err := server.Shutdown(ctx); err != nil {
		return errors.Join(fmt.Errorf("stop the server: %w", err), server.Close())
	}
	return nil
}
