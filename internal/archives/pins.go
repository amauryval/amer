package archives

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/amauryval/amer/internal/store"
)

// ErrPinned is the refusal to remove a pinned archive.
var ErrPinned = errors.New("the archive is pinned")

// held is where an archive is, read afresh before it is changed.
type held struct {
	disk, storage copies
	onDisk        bool
	onStorage     bool
}

// find tells where an archive is, store.ErrNotFound when nowhere. A storage that cannot be read
// fails: nothing is changed on one side alone.
func (a *Archives) find(ctx context.Context, name string) (held, error) {
	var found held
	if !isName(name) {
		return found, store.ErrNotFound
	}
	var err error
	if found.disk, err = a.local(); err != nil {
		return found, err
	}
	if a.bucket != nil {
		if found.storage, err = a.listCopies(ctx); err != nil {
			return found, err
		}
	}
	_, found.onDisk = found.disk.sizes[name]
	_, found.onStorage = found.storage.sizes[name]
	if !found.onDisk && !found.onStorage {
		return found, store.ErrNotFound
	}
	return found, nil
}

// change runs fn on an archive that exists, in turn.
func (a *Archives) change(ctx context.Context, name string, fn func(held) error) error {
	release, err := a.take(ctx)
	if err != nil {
		return err
	}
	defer release()
	found, err := a.find(ctx, name)
	if err != nil {
		return err
	}
	defer a.forget()
	return fn(found)
}

// Pin keeps an archive until it is unpinned, or changes its label.
func (a *Archives) Pin(ctx context.Context, name, label string) error {
	return a.change(ctx, name, func(found held) error {
		err := a.writeFile(name+pinSuffix, func(w io.Writer) error {
			_, err := io.WriteString(w, label)
			return err
		})
		if err != nil || !found.onStorage {
			return err
		}
		return a.bucket.Put(ctx, name+pinSuffix, strings.NewReader(label))
	})
}

// Unpin lets the retention remove an archive again.
func (a *Archives) Unpin(ctx context.Context, name string) error {
	return a.change(ctx, name, func(held) error {
		// The storage first: a pin it kept would still be shown.
		if a.bucket != nil {
			if err := a.bucket.Remove(ctx, name+pinSuffix); err != nil {
				return err
			}
		}
		return removeIfThere(a.path(name + pinSuffix))
	})
}

// Remove removes an archive from the disk and the storage, ErrPinned for a pinned one.
func (a *Archives) Remove(ctx context.Context, name string) error {
	return a.change(ctx, name, func(found held) error {
		_, onDisk := found.disk.labels[name]
		_, onStorage := found.storage.labels[name]
		if onDisk || onStorage {
			return ErrPinned
		}
		if a.bucket != nil {
			if err := a.bucket.Remove(ctx, name+sealedSuffix); err != nil {
				return err
			}
		}
		return removeIfThere(a.path(name))
	})
}

// Discard removes from the disk an archive that turned out useless.
func (a *Archives) Discard(name string) error {
	release, err := a.take(context.Background())
	if err != nil {
		return err
	}
	defer release()
	return removeIfThere(a.path(name))
}
