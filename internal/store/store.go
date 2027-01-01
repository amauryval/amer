// Package store is the storage of Amer: the schema, the single writer and the read pool.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/amauryval/amer/internal/schema"
)

const (
	queueCapacity = 100
)

// DatabaseFile is the name of the database in its work directory.
const DatabaseFile = "amer.db"

// Options holds what a store is opened with.
type Options struct {
	Dir    string
	Series []Series
	Hooks  []Hook
	Logger *slog.Logger
	// AdminRole is the administrator's role at the provider, which no table names.
	AdminRole string
	// Migrations is where the migrations of the project are, the zero value giving none.
	Migrations Migrations
	// Checking says the database is only checked, for a restore: no file of the migrations is written.
	Checking bool
	// Listener is told what changed once it is committed, nil when nobody listens.
	Listener Listener
	// BeforeFiles is called before the missing files of the components are applied to a database
	// that holds tables, nil making no copy. undo is called when they are undone.
	BeforeFiles func(ctx context.Context, snapshot func(context.Context, string) error) (undo func() error, err error)
}

// Listener is told, on the goroutine that asked for it, what a commit changed.
type Listener interface {
	// Written names the tables written, each with whether a visitor sees something of it change.
	Written(tables map[string]bool)
	// Changed names the tables a change of the schema touches.
	Changed(tables []string)
}

// Series is the numbered SQL files of one component.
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
	// migrations are those of the project.
	migrations Migrations
	checking   bool
	// recording says each change of the tables is kept with its migration.
	recording     bool
	declaredHooks []Hook
	// adminRole is the administrator's role, "" when the store is opened without a sign-in.
	adminRole string
	listener  Listener
	jobs      chan func()

	jobHistory func() int
	// beforeFiles is Options.BeforeFiles.
	beforeFiles func(context.Context, func(context.Context, string) error) (func() error, error)
	guard       guard
	stats       stats
	uses        uses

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
	if err := checkSeries(opts.Series); err != nil {
		return nil, err
	}
	s := newStore(opts)
	if err := s.open(ctx, opts); err != nil {
		if releaseErr := s.release(); releaseErr != nil {
			s.logger.Error("release the store", "error", releaseErr)
		}
		return nil, err
	}
	go s.run()
	// Before anything is served: nothing but the caller holds the store yet.
	if !opts.Checking {
		if err := s.RemoveUnfinishedCopy(ctx); err != nil {
			return nil, errors.Join(fmt.Errorf("remove the table of a copy cut short: %w", err), s.Close())
		}
	}
	return s, nil
}

func newStore(opts Options) *Store {
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Store{
		path:          filepath.Join(opts.Dir, DatabaseFile),
		logger:        logger,
		queue:         make(chan *request, queueCapacity),
		series:        opts.Series,
		migrations:    opts.Migrations,
		checking:      opts.Checking,
		declaredHooks: opts.Hooks,
		adminRole:     opts.AdminRole,
		listener:      opts.Listener,
		jobs:          make(chan func(), queueCapacity),
		stopped:       make(chan struct{}),
		closing:       make(chan struct{}),
		beforeFiles:   opts.BeforeFiles,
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
	if err := s.migrate(ctx); err != nil {
		return err
	}
	if err := s.startRecording(ctx); err != nil {
		return err
	}
	loaded, err := loadCatalog(ctx, s.writer)
	if err != nil {
		return fmt.Errorf("the rules of the tables: %w", err)
	}
	s.catalog.Store(loaded)
	s.warnAdminRole(loaded.schema)
	if s.hooks, err = groupHooks(opts.Hooks, loaded.tables); err != nil {
		return err
	}
	if s.readers, err = openReaders(ctx, s.path); err != nil {
		return err
	}
	return s.guard.install(s.writer)
}

// warnAdminRole tells the tables and functions whose rules, from a component's files, name the administrator's role.
func (s *Store) warnAdminRole(current *schema.Schema) {
	if s.adminRole == "" {
		return
	}
	for _, table := range current.TablesNaming(s.adminRole) {
		s.logger.Warn("A table names the administrator's role, which may everything already", "table", table)
	}
	for _, function := range current.FunctionsNaming(s.adminRole) {
		s.logger.Warn("A function names the administrator's role, which may everything already", "function", function)
	}
}

// Current returns the schema and its version, read together.
func (s *Store) Current() (*schema.Schema, int) {
	current := s.catalog.Load()
	return current.schema, current.version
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
