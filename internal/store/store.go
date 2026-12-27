// Package store is the storage of Amer: the migrations, the single writer and the read pool.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/amauryval/amer/internal/schema"
)

const (
	databaseFile  = "amer.db"
	queueCapacity = 100
)

// Options holds what a store is opened with.
type Options struct {
	Dir    string
	Series []Series
	// MigrationsDir is the writable directory of the project's series, given instead of its files.
	MigrationsDir string
	Hooks         []Hook
	Logger        *slog.Logger
}

// Series is the migrations of one component; the component "" is the project's own series.
type Series struct {
	Component string
	Files     fs.FS
}

// Store is one open database: its single writer and its read-only pool.
type Store struct {
	path    string
	logger  *slog.Logger
	lock    *fileLock
	writeDB *sql.DB
	writer  *sql.Conn
	readers *sql.DB
	catalog atomic.Pointer[catalog]
	hooks   map[string][]Hook
	series  []Series
	dir     string // of the project's migrations, "" when they cannot change
	jobs    chan func()
	guard   guard
	stats   stats

	queue     chan *request
	stopped   chan struct{}
	closing   chan struct{}
	closeOnce sync.Once
	mu        sync.RWMutex
	closed    bool
	closeErr  error
}

// Open locks the work directory, applies the missing migrations and starts the writer.
func Open(ctx context.Context, opts Options) (*Store, error) {
	series, err := orderSeries(opts.Series)
	if err != nil {
		return nil, err
	}
	if opts.MigrationsDir != "" && slices.ContainsFunc(series, func(s Series) bool {
		return s.Component == "" && s.Files != nil
	}) {
		return nil, errors.New("the project's migrations are given both as files and as a directory")
	}
	s := newStore(opts)
	s.series = series
	if err := s.open(ctx, opts); err != nil {
		if releaseErr := s.release(); releaseErr != nil {
			s.logger.Error("release the store", "error", releaseErr)
		}
		return nil, err
	}
	go s.run()
	return s, nil
}

func newStore(opts Options) *Store {
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Store{
		path:    filepath.Join(opts.Dir, databaseFile),
		logger:  logger,
		queue:   make(chan *request, queueCapacity),
		dir:     opts.MigrationsDir,
		jobs:    make(chan func(), queueCapacity),
		stopped: make(chan struct{}),
		closing: make(chan struct{}),
	}
}

func (s *Store) open(ctx context.Context, opts Options) error {
	if err := os.MkdirAll(opts.Dir, 0o700); err != nil {
		return fmt.Errorf("create the work directory: %w", err)
	}
	var err error
	if s.lock, err = acquireLock(ctx, opts.Dir); err != nil {
		return err
	}
	if err := s.openWriter(ctx); err != nil {
		return err
	}
	series, err := s.currentSeries()
	if err != nil {
		return err
	}
	all, err := s.migrate(ctx, opts.Dir, series)
	if err != nil {
		return err
	}
	loaded, err := loadCatalog(ctx, s.writer, all)
	if err != nil {
		return fmt.Errorf("the rules of the applied migrations: %w", err)
	}
	s.catalog.Store(loaded)
	if s.hooks, err = groupHooks(opts.Hooks, loaded.tables); err != nil {
		return err
	}
	if s.readers, err = openReaders(ctx, s.path); err != nil {
		return err
	}
	return s.guard.install(s.writer)
}

// Current returns the schema and its version, read together.
func (s *Store) Current() (*schema.Schema, int) {
	current := s.catalog.Load()
	return current.schema, current.version
}

// PublicFunctions names the functions the migrations open to the public.
func (s *Store) PublicFunctions() []string {
	return slices.Sorted(maps.Keys(s.catalog.Load().schema.PublicFunctions))
}

// Close refuses new writes, answers the accepted ones, then releases the database.
// It must not be called from within a write.
func (s *Store) Close() error {
	s.closeOnce.Do(func() {
		close(s.closing)
		s.mu.Lock()
		s.closed = true
		close(s.queue)
		s.mu.Unlock()
		<-s.stopped
		s.closeErr = s.release()
	})
	return s.closeErr
}

func (s *Store) isClosing() bool {
	select {
	case <-s.closing:
		return true
	default:
		return false
	}
}
