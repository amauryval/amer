// Package api serves the HTTP API and the admin of an instance.
package api

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/amauryval/amer/internal/limits"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/turns"
)

const maxBodyBytes = 10 << 20

// State reports the state of the storage.
type State interface {
	Status(ctx context.Context) (store.Status, error)
}

// Config is what the handler is built from.
type Config struct {
	SharedFiles func(http.Handler)
	State       State
	Records     Records
	Writes      Writes
	Files       Files
	Contents    Contents
	// MaxFileBytes is the largest content sent, asked at each; the other requests keep 10 MiB.
	MaxFileBytes func() int64
	// Room holds the room of a content until release is called, and refuses one that would leave the
	// disk too little; nil refuses none.
	Room     func(size int64) (release func(), err error)
	Settings Settings
	DiskInfo func() (uint64, *uint64)
	Diagram  Diagram
	// Migrations tells and gathers the migrations of the project.
	Migrations Migrations
	Versions   Versions
	// DataFiles reads the CSV and Parquet files as tables.
	DataFiles DataFiles
	// TableCopies makes tables of the data files.
	TableCopies TableCopies
	// Layers lists the layers of the geographic files to import.
	Layers LayerFiles
	// TileSources and Tiles make the vector tiles of the geometries.
	TileSources TileSources
	Tiles       TileMaker
	// Projector converts the geometries of the reads asking another projection.
	Projector Projector
	// FileMaps reads the rows of a data file one by one and as tiles.
	FileMaps FileMaps
	// FileTurns orders the readings the tiles of the data files take.
	FileTurns FileTurns
	// Exports reads the whole tables, and Parquet makes their Parquet files, nil for none.
	Exports Exports
	Parquet ParquetMaker
	// Lifetime ends when the instance stops, which cuts the exports under way; nil never.
	Lifetime context.Context
	// Limits counts what each visitor asks, nil for a guard without a rate.
	Limits *limits.Guard
	// Front is the front of the project, served at the root, nil without one.
	Front fs.FS
	// Pages give the head of the front's pages, by path.
	Pages map[string]PageFunc
	// PrivatePages marks the paths that forbid storage and indexing.
	PrivatePages map[string]bool
	// BasePath is the prefix the addresses of Amer are under, "" for none, checked by CheckBasePath.
	BasePath string
	// AppHomePath is the project's optional home path, checked by CheckAppHomePath.
	AppHomePath string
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
	logger    *slog.Logger

	maxFileBytes func() int64
	room         func(size int64) (release func(), err error)
	diskInfo     func() (uint64, *uint64)
	settings     Settings
	diagram      Diagram
	migrations   Migrations
	versions     Versions
	tileSources  TileSources
	dataFiles    DataFiles
	tableCopies  TableCopies
	layers       LayerFiles
	tiles        TileMaker
	projector    Projector
	fileMaps     FileMaps
	fileTurns    FileTurns
	readings     *turns.Turns // of the rows and the columns of the data files
	limits       *limits.Guard
	front        *front
	exports      Exports
	parquet      ParquetMaker
	lifetime     context.Context
	exporting    chan struct{} // the places of the exports, held until received
	packing      chan struct{} // those of the Parquet files, held while made
	// exportingAdmin is that of the administrator.
	exportingAdmin chan struct{}
	tilePaths      *http.ServeMux // tells the addresses of the tiles, counted apart
	exportPaths    *http.ServeMux // those of the exports
	base           string         // the prefix of the addresses of Amer
	appHomePath    string
	origin         string            // the public scheme and host, "" when unknown
	taken          map[string]string // what of the project's holds a first element of an address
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
		exports: config.Exports, parquet: config.Parquet, lifetime: config.Lifetime, exporting: make(chan struct{}, exportsAtOnce),
		packing:        make(chan struct{}, parquetsAtOnce),
		exportingAdmin: make(chan struct{}, 1),
		room:           config.Room,
		settings:       config.Settings,
		diskInfo:       config.DiskInfo,
		diagram:        config.Diagram,
		migrations:     config.Migrations,
		versions:       config.Versions,
		tileSources:    config.TileSources,
		dataFiles:      config.DataFiles,
		tableCopies:    config.TableCopies,
		layers:         config.Layers,
		tiles:          config.Tiles,
		projector:      config.Projector,
		fileMaps:       config.FileMaps,
		fileTurns:      config.FileTurns,
		readings:       turns.New(readingsAtOnce, readingsEach),
		limits:         config.Limits,
		files:          config.Files,
		contents:       config.Contents,
		maxFileBytes:   config.MaxFileBytes,
		state:          config.State,
		records:        config.Records,
		writes:         config.Writes,
		schema:         config.Schema,
		jobs:           config.Jobs,
		archives:       config.Archives,
		functions:      config.Functions,
		signIn:         config.SignIn,
		hub:            config.Hub,
		origins:        http.NewCrossOriginProtection(),
		admin:          config.Admin,
		logger:         config.Logger,
		base:           config.BasePath,
		appHomePath:    config.AppHomePath,
		origin:         config.PublicOrigin,
		taken:          TakenNames(config.Functions, config.Pages),
	}
	if s.lifetime == nil {
		s.lifetime = context.Background()
	}
	functions := s.functionMux()
	if config.Front != nil {
		s.front = newFront(config.Front, config.PublicOrigin)
		s.routePages(config.Pages, config.PrivatePages)
	}
	handler := secureHeaders(s.routed(functions, config.GuardHost))
	if config.SharedFiles != nil {
		config.SharedFiles(secureHeaders(http.HandlerFunc(s.sharedFile)))
	}
	return handler
}

// routed serves Amer's routes and the project's behind the guards, apart under a prefix.
func (s *server) routed(functions *http.ServeMux, guardHost bool) http.Handler {
	own, project := s.ownMux(), limitBody(maxBodyBytes, s.addressed(functions))
	s.tilePaths, s.exportPaths = apartPaths()
	ownCounted := func(r *http.Request) bool { return s.countedOwn(own, r) }
	projectCounted := func(r *http.Request) bool { return s.countedProject(functions, r) }
	if s.base == "" {
		own.HandleFunc("/", project)
		counted := func(r *http.Request) bool {
			if isAPI(r.URL.Path) {
				return ownCounted(r)
			}
			return projectCounted(r)
		}
		return s.ofAPI(s.announceDeprecation(s.guarded(s.byAPI(own), counted, guardHost)))
	}
	own.HandleFunc("/", s.notFound)
	own.HandleFunc("/api", s.notFound)
	own.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) { s.redirectUnder(w, r, adminPrefix) })
	outer := http.NewServeMux()
	outer.HandleFunc("/", project)
	return s.under(s.ofAPI(s.announceDeprecation(s.guarded(s.byAPI(s.keptUnder(own)), ownCounted, guardHost))),
		s.guarded(outer, projectCounted, guardHost))
}

// guarded puts the guards of every request before next.
func (s *server) guarded(next http.Handler, counted func(*http.Request) bool, guardHost bool) http.Handler {
	handler := s.limitGuard(counted, s.originGuard(s.withCaller(next)))
	if guardHost {
		handler = s.hostGuard(handler)
	}
	return handler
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
