// Package archives makes, keeps, sends and restores the archives of an instance.
package archives

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/s3"
)

const (
	directory       = "archives"
	temporaryPrefix = "tmp-"
	pinSuffix       = ".pinned"
	sealedSuffix    = ".sealed"
)

// Bucket is the storage the archives are copied to.
type Bucket interface {
	Put(ctx context.Context, name string, content io.Reader) error
	Get(ctx context.Context, name string) (io.ReadCloser, error)
	List(ctx context.Context) ([]s3.Object, error)
	Remove(ctx context.Context, name string) error
}

// Source is what an archive is made of.
type Source struct {
	// Snapshot copies the database into a path that does not exist.
	Snapshot func(ctx context.Context, path string) error
	Contents Contents
}

// Contents reads the contents of the files.
type Contents interface {
	Open(id string) (io.ReadSeekCloser, error)
	// Hold keeps any content from being removed until release is called.
	Hold() (release func())
}

// Tell says the step under way and how far it is, a total of 0 being unknown.
type Tell func(step string, done, total int64)

// Config is what the archives of a work directory are kept with.
type Config struct {
	WorkDir string
	// Key encrypts the copies, and reads an encrypted archive.
	Key    string
	Bucket Bucket // nil without a storage
	Logger *slog.Logger
	// Free reads the room left on the disk, nil for that of the system.
	Free disk.Reading
}

// Archives are those of a work directory and of its storage, one operation on them at a time.
type Archives struct {
	workDir, dir string
	key          string
	bucket       Bucket
	logger       *slog.Logger
	turn         chan struct{}
	remote       remoteList
	free         disk.Reading
}

// New creates the directory of the archives.
func New(config Config) (*Archives, error) {
	dir := filepath.Join(config.WorkDir, directory)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create the directory of the archives: %w", err)
	}
	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Archives{workDir: config.WorkDir, dir: dir, key: config.Key, bucket: config.Bucket,
		logger: logger, turn: make(chan struct{}, 1), free: config.Free}, nil
}

// room refuses, with disk.ErrFull, to write size bytes that would leave the disk too little room.
func (a *Archives) room(size int64) error {
	return disk.Check(a.free, a.workDir, size)
}

// take waits for the operation under way, then gives the turn until release is called.
func (a *Archives) take(ctx context.Context) (release func(), err error) {
	select {
	case a.turn <- struct{}{}:
		return func() { <-a.turn }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (a *Archives) path(name string) string {
	return filepath.Join(a.dir, name)
}

// removeTemporary removes what an interrupted operation left. The turn is held.
func (a *Archives) removeTemporary() error {
	entries, err := os.ReadDir(a.dir)
	if err != nil {
		return fmt.Errorf("list the archives: %w", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), temporaryPrefix) {
			if err := os.Remove(a.path(entry.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("remove what was left: %w", err)
			}
		}
	}
	return nil
}

// writeFile writes a file whole, synced, then names it.
func (a *Archives) writeFile(name string, write func(io.Writer) error) (err error) {
	file, err := os.CreateTemp(a.dir, temporaryPrefix+"*")
	if err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}
	named := false
	defer func() {
		if !named {
			err = errors.Join(err, os.Remove(file.Name()))
		}
	}()
	err = write(file)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	if err := os.Rename(file.Name(), a.path(name)); err != nil {
		return fmt.Errorf("name %s: %w", name, err)
	}
	named = true
	return syncDirectory(a.dir)
}

func syncDirectory(path string) error {
	dir, err := os.Open(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("open %q: %w", path, err)
	}
	if err := errors.Join(dir.Sync(), dir.Close()); err != nil {
		return fmt.Errorf("sync %q: %w", path, err)
	}
	return nil
}

func removeIfThere(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove: %w", err)
	}
	return nil
}
