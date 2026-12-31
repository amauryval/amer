// Package datafile reads a CSV or a Parquet kept as a file as a table, its columns and its rows, by
// DuckDB, where the file is.
package datafile

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	memoryLimit = "512MB"
	// atOnce bounds the readings of all the callers, each being held to a few of them by who asks.
	atOnce = 16
	// streamsAtOnce bounds the readings of a whole file, which the pages do not wait for.
	streamsAtOnce = 2
)

// The failures of a reading, by their code and, for a file that cannot be read, why.
const (
	CodeUnreadable = "unreadable_data"
	CodeTooLong    = "too_long"

	paramReason = "reason"
	// ReasonFormat is a file of another kind, ReasonContent one that is broken.
	ReasonFormat  = "format"
	ReasonContent = "content"
)

// ErrUnavailable says no file can be read: the extension a GeoParquet needs is missing, or the
// instance stops.
var ErrUnavailable = errors.New("the data files cannot be read")

// Failure is what keeps a file from being read; its cause is for the operator alone.
type Failure struct {
	Code   string
	Params map[string]any
	cause  error
}

func (f *Failure) Error() string {
	if f.cause == nil {
		return f.Code
	}
	return f.Code + ": " + f.cause.Error()
}

func (f *Failure) Unwrap() error {
	return f.cause
}

// Unreadable is the failure of a file that cannot be read, for one of the reasons.
func Unreadable(reason string, cause error) *Failure {
	return &Failure{Code: CodeUnreadable, Params: map[string]any{paramReason: reason}, cause: cause}
}

// Contents says where the contents are, which are opened by their identifier alone.
type Contents interface {
	Root() string
	// Cache is the directory of what is made of the contents.
	Cache() string
	// UTF8 is where a content is read in UTF-8, made in the room asked when it is not there.
	UTF8(ctx context.Context, id string, room Room) (string, error)
	// Path is where a content is, fs.ErrNotExist when there is none.
	Path(id string) (string, error)
}

// Room holds room on the disk until release is called, and refuses what it has not.
type Room = func(size int64) (release func(), err error)

// Source is the content of a file to read.
type Source struct {
	Content     string // its identifier, under which the content never changes
	Digest      string
	Type        string // the type of the file, "" for a link
	Corrections map[string]schema.Type
	Layer       string // the layer asked of a geographic file, "" for none
}

// SourceOf is what to read of a file found.
func SourceOf(found store.FoundFile) Source {
	src := Source{Content: found.Content, Corrections: found.Columns}
	src.Digest, _ = found.Record[schema.FileDigest].(string)
	if !found.Link {
		src.Type, _ = found.Record[schema.FileType].(string)
	}
	return src
}

// Reader reads the data files of an instance.
type Reader struct {
	contents Contents
	room     Room
	// plain reads with what DuckDB holds, spatial reads the geometries too.
	plain, spatial *duck.Engine
	slots, streams chan struct{}
	// base ends when the reader closes, and every reading with it.
	base     context.Context
	stop     context.CancelFunc
	running  sync.WaitGroup
	mu       sync.Mutex
	closed   bool
	profiles map[string]*profile
}

// New creates a reader of the contents, keeping in dir the extension and what spills. Nothing is
// opened before the first reading.
func New(dir string, contents Contents, room Room, logger *slog.Logger) *Reader {
	base, stop := context.WithCancel(context.Background())
	return &Reader{
		contents: contents,
		room:     room,
		plain:    newEngine(dir, contents, "tmp-data", logger, false),
		spatial:  newEngine(dir, contents, "tmp-geo", logger, true),
		slots:    make(chan struct{}, atOnce), streams: make(chan struct{}, streamsAtOnce),
		base: base, stop: stop, profiles: map[string]*profile{},
	}
}

func newEngine(dir string, contents Contents, temporary string, logger *slog.Logger, spatial bool) *duck.Engine {
	options := duck.Options{
		Extensions:  filepath.Join(dir, "extensions"),
		Temporary:   filepath.Join(dir, temporary),
		Memory:      memoryLimit,
		Threads:     max(1, runtime.NumCPU()/2),
		Connections: atOnce + streamsAtOnce,
		Settings: []string{
			// The contents and what is made of them alone are opened, whatever a question or a file names.
			"SET allowed_directories = [" + directory(contents.Root()) + ", " + directory(contents.Cache()) + "]",
			"SET TimeZone = 'UTC'",
		},
	}
	if spatial {
		options.Spatial, options.Unavailable = true, ErrUnavailable
		options.Warning = "The GeoParquet files cannot be read: the spatial extension of DuckDB cannot be loaded"
	}
	return duck.New(options, logger)
}

// locate is where the content of a source is.
func (r *Reader) locate(src Source) (string, error) {
	return r.contents.Path(src.Content)
}

// vanished tells a content removed while it was read from one that is broken.
func (r *Reader) vanished(src Source, err *error) {
	var failed *Failure
	if errors.As(*err, &failed) && failed.cause != nil {
		if _, missing := r.locate(src); missing != nil {
			*err = missing
		}
	}
}

func directory(path string) string {
	return duck.Literal(path + string(filepath.Separator))
}

// converted is where a content is read in UTF-8, outside the time and the slot of a reading: given up
// with the request or when the reader closes.
func (r *Reader) converted(ctx context.Context, src Source) (string, error) {
	if !r.begin() {
		return "", ErrUnavailable
	}
	defer r.running.Done()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(r.base, cancel)()
	path, err := r.contents.UTF8(ctx, src.Content, r.room)
	switch {
	case errors.Is(err, files.ErrNotText):
		return "", Unreadable(ReasonContent, err)
	case err != nil && ctx.Err() != nil:
		return "", r.givenUp(ctx.Err())
	}
	return path, err
}

// readable is where the content of a profile is read from.
func (r *Reader) readable(ctx context.Context, src Source, p *profile) (string, error) {
	if p.csv != nil && p.csv.converted {
		return r.converted(ctx, src)
	}
	return r.locate(src)
}

// Close gives up every reading and releases DuckDB.
func (r *Reader) Close() error {
	r.mu.Lock()
	r.closed = true
	r.stop()
	r.mu.Unlock()
	r.running.Wait()
	return errors.Join(r.plain.Close(), r.spatial.Close())
}

func (r *Reader) begin() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}
	r.running.Add(1)
	return true
}
