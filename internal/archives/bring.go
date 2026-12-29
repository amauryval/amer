package archives

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/amauryval/amer/internal/sealed"
	"github.com/amauryval/amer/internal/store"
)

const stepFetch = "fetch"

// bring gives the path of the archive in clear: a name of the disk or of the storage, or else a
// file, encrypted or not. cleanup removes the copy made to read it. The turn is held.
func (a *Archives) bring(ctx context.Context, archive string, tell Tell) (path string, cleanup func() error, err error) {
	if isName(archive) {
		path, cleanup, err := a.kept(ctx, archive, tell)
		if !errors.Is(err, fs.ErrNotExist) {
			return path, cleanup, err
		}
	}
	return a.fromFile(ctx, archive, tell)
}

// kept gives the archive of a name from the disk or else from the storage, fs.ErrNotExist when
// neither has it.
func (a *Archives) kept(ctx context.Context, name string, tell Tell) (path string, cleanup func() error, err error) {
	none := func() error { return nil }
	_, err = os.Stat(a.path(name))
	if err == nil {
		return a.path(name), none, nil
	}
	if !errors.Is(err, fs.ErrNotExist) || a.bucket == nil {
		return "", none, err
	}
	return a.fetch(ctx, name, tell)
}

func (a *Archives) fetch(ctx context.Context, name string, tell Tell) (path string, cleanup func() error, err error) {
	none := func() error { return nil }
	storage, err := a.listCopies(ctx)
	if err != nil {
		return "", none, err
	}
	size, there := storage.sizes[name]
	if !there {
		return "", none, fs.ErrNotExist
	}
	content, err := a.bucket.Get(ctx, name+sealedSuffix)
	if err != nil {
		return "", none, fmt.Errorf("fetch %s: %w", name, err)
	}
	defer func() { err = errors.Join(err, content.Close()) }()
	return a.decrypt(content, &meter{ctx: ctx, step: stepFetch, total: size, tell: tell})
}

func (a *Archives) fromFile(ctx context.Context, path string, tell Tell) (clear string, cleanup func() error, err error) {
	none := func() error { return nil }
	file, err := os.Open(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return "", none, fmt.Errorf("%w: no archive %q", store.ErrNotFound, path)
	}
	if err != nil {
		return "", none, &Refusal{Reason: Unreadable, cause: err}
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	head := make([]byte, len(sealed.Mark))
	read, err := file.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", none, &Refusal{Reason: Unreadable, cause: err}
	}
	if !bytes.Equal(head[:read], sealed.Mark) {
		return path, none, nil
	}
	info, err := file.Stat()
	if err != nil {
		return "", none, err
	}
	return a.decrypt(file, &meter{ctx: ctx, step: stepFetch, total: info.Size(), tell: tell})
}

// decrypt writes the clear form of an encrypted archive in a temporary file.
func (a *Archives) decrypt(content io.Reader, meter *meter) (path string, cleanup func() error, err error) {
	none := func() error { return nil }
	if len(a.key) < sealed.MinKey {
		return "", none, refuse(OtherKey, "no key to read an encrypted archive")
	}
	// Before the content is fetched: its clear form is no larger.
	release, err := a.room.Take(meter.total)
	if err != nil {
		return "", none, err
	}
	defer release()
	clear, err := sealed.Open(a.key, meter.reader(content))
	if err != nil {
		return "", none, sealedFailure(err)
	}
	file, err := os.CreateTemp(a.dir, temporaryPrefix+"*")
	if err != nil {
		return "", none, fmt.Errorf("create the clear copy: %w", err)
	}
	remove := func() error { return removeIfThere(file.Name()) }
	_, err = io.Copy(file, clear)
	if err = errors.Join(sealedFailure(err), file.Close()); err != nil {
		return "", none, errors.Join(err, remove())
	}
	return file.Name(), remove, nil
}
