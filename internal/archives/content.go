package archives

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"

	"github.com/amauryval/amer/internal/sealed"
	"github.com/amauryval/amer/internal/store"
)

// Download is an archive in clear: a file of the disk, or else a stream from the storage.
type Download struct {
	Name   string
	File   *os.File // nil when it comes from the storage
	Stream io.ReadCloser
}

// Close releases the download.
func (d Download) Close() error {
	if d.File != nil {
		return d.File.Close()
	}
	return d.Stream.Close()
}

type opened struct {
	io.Reader
	io.Closer
}

// Content opens an archive, store.ErrNotFound when there is none.
func (a *Archives) Content(ctx context.Context, name string) (Download, error) {
	if !isName(name) {
		return Download{}, store.ErrNotFound
	}
	found := Download{Name: name}
	file, err := os.Open(a.path(name))
	if err == nil {
		found.File = file
		return found, nil
	}
	if !errors.Is(err, fs.ErrNotExist) || a.bucket == nil {
		return Download{}, notFound(err)
	}
	stored, err := a.bucket.Get(ctx, name+sealedSuffix)
	if err != nil {
		return Download{}, notFound(err)
	}
	clear, err := sealed.Open(a.key, stored)
	if err != nil {
		return Download{}, errors.Join(err, stored.Close())
	}
	found.Stream = opened{clear, stored}
	return found, nil
}

func notFound(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return store.ErrNotFound
	}
	return err
}

// Exists refuses with store.ErrNotFound a name that is no archive of the disk or of the storage.
func (a *Archives) Exists(ctx context.Context, name string) error {
	listing, err := a.List(ctx)
	if err != nil {
		return err
	}
	for _, info := range listing.Archives {
		if info.Name == name {
			return nil
		}
	}
	return store.ErrNotFound
}
