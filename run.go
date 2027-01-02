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
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/demo"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/export"
	"github.com/amauryval/amer/internal/geofile"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/limits"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/settings"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tablecopy"
	"github.com/amauryval/amer/web"
)

const (
	stopTimeout       = 10 * time.Second
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 2 * time.Minute
)

// errRestart ends an instance for another to start on the data restored.
var errRestart = errors.New("start again after a restore")

// Run asks the sign-in provider, running without it while it does not answer, opens the storage and
// serves until ctx is done, then stops: no new connection, up to 10 s for the requests under way and
// the real time connections to close, then the storage closes. A restore stops it the same way and
// starts it again.
func (a *App) Run(ctx context.Context) error {
	if err := a.checkStart(); err != nil {
		return err
	}
	port := a.options.Port
	for {
		instance, cancel := context.WithCancelCause(ctx)
		err := a.runInstance(instance, func() { cancel(errRestart) }, &port)
		restart := errors.Is(context.Cause(instance), errRestart)
		cancel(nil)
		if !restart || ctx.Err() != nil {
			return err
		}
		if err != nil {
			a.options.Logger.Warn("stop before starting again", "error", err)
		}
		a.options.Logger.Info("Starting again")
	}
}

// checkStart closes the registrations and refuses what Run cannot start with.
func (a *App) checkStart() error {
	if err := api.CheckBasePath(a.options.BasePath); err != nil {
		return err
	}
	if err := api.CheckAppHomePath(a.options.AppHomePath); err != nil {
		return err
	}
	if err := a.start(); err != nil {
		return err
	}
	if err := a.options.Archives.check(); err != nil {
		return err
	}
	proxies, err := limits.ParseProxies(a.options.TrustedProxies)
	if err != nil {
		return err
	}
	a.proxies = proxies
	if err := a.checkDemo(); err != nil {
		return err
	}
	return a.checkFront()
}

// checkKept compares what the storage keeps with what the project declares.
func (a *App) checkKept(storage *store.Store) error {
	current, _ := storage.Current()
	if err := a.checkTakenAPIs(current); err != nil {
		return err
	}
	a.warnMissingFunctions(current.Functions)
	return nil
}

// checkTakenAPIs refuses a named API whose addresses are those of a function or a page of the
// project; under a prefix they cannot collide.
func (a *App) checkTakenAPIs(current *schema.Schema) error {
	if a.options.BasePath != "" {
		return nil
	}
	_, pages := a.servedFront()
	taken := api.TakenNames(a.functions, pages)
	for _, name := range current.APINames() {
		if holder := taken[name]; holder != "" {
			return fmt.Errorf("the API %q and %s have the same address: rename the latter, or give a base path",
				name, holder)
		}
	}
	return nil
}

// runInstance serves one opening of the storage until ctx is done; port is the one listened on,
// kept from an instance to the next.
func (a *App) runInstance(ctx context.Context, restart context.CancelFunc, port *int) (err error) {
	signIn, err := auth.New(ctx, a.options.Auth, api.IsLoopback(a.options.Host), a.options.BasePath,
		a.roleNames, a.options.Logger)
	if err != nil {
		return err
	}
	admin, err := a.adminFiles()
	if err != nil {
		return err
	}
	if err := a.finishRestore(ctx); err != nil {
		return err
	}
	contents, reader, closeFiles, err := a.openFiles()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeFiles()) }() // run once the storage is closed
	keeper, err := a.newArchives()
	if err != nil {
		return err
	}
	hub := realtime.New(a.currentSchema, a.channels)
	storage, maker, closeStorage, err := a.openStorage(ctx, hub, beforeFiles(keeper, contents))
	if err != nil {
		return err
	}
	a.hub.Store(hub)
	defer a.hub.Store(nil) // deferred first, so run last: a write still draining may send
	a.storage.Store(storage)
	defer func() { err = errors.Join(err, closeStorage()) }()
	closeAnalyses, err := a.openAnalyses(storage, reader)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeAnalyses()) }() // run before the storage closes
	if err := a.checkKept(storage); err != nil {
		return err
	}
	own := &archiving{Archives: keeper, app: a, storage: storage, contents: contents, restart: restart}
	kept, err := settings.Open(ctx, storage, a.options.Logger)
	if err != nil {
		return err
	}
	values := kept.Current()
	own.retention = func() archives.Retention { return retentionOf(kept.Current()) }
	storage.SetJobHistory(func() int { return kept.Current().JobHistory })
	defer keepFiles(ctx, storage, contents, a.options.Logger, func() int { return kept.Current().UnheldDays })()
	if err := a.loadDemo(ctx, demo.Target{Store: storage, Contents: contents}); err != nil {
		return err
	}
	scheduler, err := a.keepJobs(ctx, storage, own.jobs(values.ArchiveEvery, values.ArchiveAt))
	if err != nil {
		return err
	}
	own.scheduler = scheduler
	defer scheduler.Stop(stopTimeout) // run before the storage closes
	a.follow(kept, scheduler)

	config := a.served(kept, storage)
	config.Contents, config.Jobs, config.Archives, config.Tiles = contents, scheduler, own, maker
	config.Projector, config.FileTurns, config.FileMaps = maker, maker, reader
	config.SignIn, config.Hub, config.Admin, config.DataFiles = signIn, hub, admin, reader
	imports, err := geofile.New(reader, contents, a.diskRoom().Take,
		func() int64 { return kept.Current().MaxFileBytes() }, a.options.Logger)
	if err != nil {
		return err
	}
	config.Layers = imports
	config.TableCopies = tablecopy.New(imports, storage, scheduler, a.diskRoom().Take)
	parquets, err := export.NewMaker(filepath.Join(a.options.WorkDir, duckDir), a.diskRoom().Take, a.options.Logger)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, parquets.Close()) }()
	config.Exports, config.Parquet, config.Lifetime = storage, parquets, ctx
	config.SharedFiles = func(handler http.Handler) { a.sharedFiles.Store(&handler) }
	defer a.sharedFiles.Store(nil)
	return a.serve(ctx, api.New(config), hub, port)
}

// follow applies a change of the settings to what does not read them by itself.
func (a *App) follow(kept *settings.Keeper, scheduler *jobs.Scheduler) {
	kept.Watch(func(values settings.Values) {
		if err := scheduler.Reschedule(jobs.ArchiveJob, values.ArchiveAt, values.ArchiveEvery); err != nil {
			a.options.Logger.Warn("The schedule of the archive is applied at the next start", "error", err)
		}
	})
}

// served is what the handler takes from the options, the settings and the storage of an instance.
func (a *App) served(kept *settings.Keeper, storage *store.Store) api.Config {
	rate := func() int { return kept.Current().RateLimit }
	front, pages := a.servedFront()
	return api.Config{
		State: storage, Records: storage, Writes: storage, Files: storage, Schema: storage,
		Diagram: storage, Migrations: storage, Versions: storage, TileSources: storage,
		Settings:     kept,
		DiskInfo:     a.diskInfo,
		MaxFileBytes: func() int64 { return kept.Current().MaxFileBytes() },
		Room:         a.diskRoom().Take,
		Limits: limits.NewGuard(limits.Config{
			Proxies: a.proxies, Rate: rate, Logger: a.options.Logger,
			TileRate:         func() int { return kept.Current().TileRate },
			ExportRate:       func() int { return kept.Current().ExportRate },
			ExportConcurrent: func() int { return kept.Current().ExportConcurrent },
			SocketConcurrent: func() int { return kept.Current().SocketConcurrent },
		}),
		Functions:    a.functions,
		Front:        front,
		Pages:        pages,
		PrivatePages: a.privatePages,
		PublicOrigin: auth.PublicOrigin(a.options.Auth),
		BasePath:     a.options.BasePath,
		AppHomePath:  a.options.AppHomePath,
		GuardHost:    a.options.Auth.Demo,
		Logger:       a.options.Logger,
	}
}

// finishRestore carries out a restore committed and not yet applied.
func (a *App) finishRestore(ctx context.Context) (err error) {
	release, err := store.LockDir(ctx, a.options.WorkDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()
	return archives.Apply(a.options.WorkDir)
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
	if !api.HasIndex(files) {
		a.options.Logger.Warn("This build holds no admin: /admin/ answers 404")
	}
	return files, nil
}

func (a *App) serve(ctx context.Context, handler http.Handler, hub *realtime.Hub, port *int) error {
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", net.JoinHostPort(a.options.Host, strconv.Itoa(*port)))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(a.options.Logger.Handler(), slog.LevelError),
	}
	if tcp, ok := listener.Addr().(*net.TCPAddr); ok {
		*port = tcp.Port
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	a.logListening(listener.Addr(), *port)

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

func (a *App) logListening(address net.Addr, port int) {
	admin := "http://" + net.JoinHostPort(a.options.Host, strconv.Itoa(port)) + a.options.BasePath + "/admin/"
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

func (a *App) diskInfo() (uint64, *uint64) {
	free, known, err := disk.Free(a.options.WorkDir)
	if !known || err != nil {
		return disk.Reserve, nil
	}
	return disk.Reserve, &free
}
