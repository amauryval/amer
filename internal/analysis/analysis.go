// Package analysis answers a question of the project to DuckDB over records and data files, in a
// DuckDB of its own that reaches nothing else and is thrown away.
package analysis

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
	"runtime"
	"slices"
	"sync"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/turns"
)

const (
	memoryLimit = "256MB"
	spillLimit  = "4GB"
	// atOnce is how many questions are answered at once, analysesEach by visitor so that none waits for
	// another.
	atOnce       = 8
	analysesEach = 2
	stagingName  = "amer_staging"
)

var (
	// ErrQuestion is a question DuckDB or SQLite refuses.
	ErrQuestion = errors.New("the question cannot be answered")
	// ErrUnreadable is a file that cannot be read as a table.
	ErrUnreadable = errors.New("the data file cannot be read")
	// ErrUnavailable says DuckDB, or the extension the question needs, cannot be opened.
	ErrUnavailable = errors.New("DuckDB is unavailable")
)

// Analysis is a question to DuckDB over records and data files.
type Analysis struct {
	Sources map[string]Source // by the name the question gives them
	Query   string
	Args    []any
	Spatial bool // whether the question uses the functions over geometries
}

// Source is what a name of a question reads: records or a data file.
type Source struct {
	query, file string
	args        []any
}

// Records is the source of the records a question to SQLite chooses.
func Records(query string, args ...any) Source {
	return Source{query: query, args: args}
}

// DataFile is the source of a data file, by its identifier.
func DataFile(id string) Source {
	return Source{file: id}
}

// Storage gives the records and finds the files.
type Storage interface {
	Query(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	FindFile(ctx context.Context, id string, who rules.Who) (store.FoundFile, error)
}

// Files says how a data file is read.
type Files interface {
	Select(ctx context.Context, src datafile.Source) (query string, spatial bool, err error)
}

// Analyzer answers the questions of an instance, two at once for each visitor.
type Analyzer struct {
	storage Storage
	files   Files
	// plain and spatial open the DuckDB of a question, spatial with the extension over geometries.
	plain, spatial *duck.Engine
	scratch        string // where the questions spill, each in a directory of its own
	slots          *turns.Turns
	// base ends when the analyzer closes, and every question with it.
	base    context.Context
	stop    context.CancelFunc
	running sync.WaitGroup
	mu      sync.Mutex
	closed  bool
}

// New creates an analyzer keeping in dir the extension and what spills, and removes what a previous
// run left there. No DuckDB is opened before the first question.
func New(dir string, storage Storage, files Files, logger *slog.Logger) (*Analyzer, error) {
	scratch := filepath.Join(dir, "analysis")
	if err := os.RemoveAll(scratch); err != nil {
		return nil, fmt.Errorf("remove what a question left: %w", err)
	}
	base, stop := context.WithCancel(context.Background())
	return &Analyzer{
		storage: storage, files: files, scratch: scratch,
		plain:   newEngine(dir, scratch, logger, false),
		spatial: newEngine(dir, scratch, logger, true),
		slots:   turns.New(atOnce, analysesEach), base: base, stop: stop,
	}, nil
}

func newEngine(dir, scratch string, logger *slog.Logger, spatial bool) *duck.Engine {
	options := duck.Options{
		Extensions:  filepath.Join(dir, "extensions"),
		Temporary:   filepath.Join(scratch, "check"),
		Memory:      memoryLimit,
		Threads:     max(1, runtime.NumCPU()/2),
		Connections: 1,
		Settings: []string{
			"SET max_temp_directory_size = " + duck.Literal(spillLimit),
			"SET TimeZone = 'UTC'",
		},
	}
	if spatial {
		options.Spatial, options.Unavailable = true, ErrUnavailable
		options.Warning = "The analyses over geometries are unavailable: the spatial extension of DuckDB cannot be loaded"
	}
	return duck.New(options, logger)
}

// Analyze asks the question and gives read its rows, open during the call alone. It returns
// store.ErrClosed once the analyzer closes, and the error of read as it is.
func (a *Analyzer) Analyze(ctx context.Context, asked Analysis, read func(*sql.Rows) error) error {
	if !a.begin() {
		return store.ErrClosed
	}
	defer a.running.Done()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(a.base, cancel)()
	release, err := a.slots.Take(ctx, rules.VisitorOf(ctx))
	if err != nil {
		return a.failure(ctx, err)
	}
	defer release()
	return a.answer(ctx, asked, read)
}

// Close gives up every question and releases DuckDB.
func (a *Analyzer) Close() error {
	a.mu.Lock()
	a.closed = true
	a.stop()
	a.mu.Unlock()
	a.running.Wait()
	return errors.Join(a.plain.Close(), a.spatial.Close())
}

func (a *Analyzer) begin() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return false
	}
	a.running.Add(1)
	return true
}

// failure is what a question that failed says: given up, closed, or what err tells.
func (a *Analyzer) failure(ctx context.Context, err error) error {
	switch {
	case a.base.Err() != nil:
		return store.ErrClosed
	case ctx.Err() != nil:
		return ctx.Err()
	default:
		return err
	}
}

// fileSource is a data file of a question, and how it is read.
type fileSource struct {
	name, query string
}

// filesOf finds the files named, as the code of the project opens them, and whether one of them takes
// the spatial extension.
func (a *Analyzer) filesOf(ctx context.Context, sources map[string]Source) ([]fileSource, bool, error) {
	var found []fileSource
	spatial := false
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		id := sources[name].file
		if id == "" {
			continue
		}
		file, err := a.storage.FindFile(ctx, id, rules.Who{Administrator: true})
		if err != nil {
			return nil, false, fmt.Errorf("find the file %q: %w", id, err)
		}
		query, geometries, err := a.files.Select(ctx, datafile.SourceOf(file))
		if err != nil {
			return nil, false, fileFailure(id, err)
		}
		found, spatial = append(found, fileSource{name: name, query: query}), spatial || geometries
	}
	return found, spatial, nil
}

func fileFailure(id string, err error) error {
	var failed *datafile.Failure
	switch {
	case errors.As(err, &failed):
		return fmt.Errorf("%w: %q: %w", ErrUnreadable, id, err)
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("the content of the file %q is gone: %w", id, errors.Join(store.ErrNotFound, err))
	case errors.Is(err, datafile.ErrUnavailable):
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	default:
		return fmt.Errorf("read the file %q: %w", id, err)
	}
}

// ours are the failures of DuckDB that say nothing of what was asked.
var ours = []duckdb.ErrorType{
	duckdb.ErrorTypeOutOfMemory, duckdb.ErrorTypeInternal, duckdb.ErrorTypeFatal, duckdb.ErrorTypeInterrupt,
}

// blamed marks err as being of the kind given, unless DuckDB failed by itself.
func blamed(kind, err error) error {
	var failed *duckdb.Error
	if errors.As(err, &failed) && slices.Contains(ours, failed.Type) {
		return err
	}
	return fmt.Errorf("%w: %w", kind, err)
}
