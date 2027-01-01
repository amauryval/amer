package archives

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/sealed"
)

const stepSend = "send"

// Nightly makes an archive, removes from the disk what is no longer to be kept, then sends to the
// storage what it lacks and prunes it.
func (a *Archives) Nightly(ctx context.Context, reason Reason, source Source, tell Tell) error {
	return a.Rotate(ctx, reason, source, tell, Retention{Days: keptDays, Weeks: keptWeeks, Others: keptOthers})
}

// Rotate creates an archive and applies one policy to both destinations.
func (a *Archives) Rotate(ctx context.Context, reason Reason, source Source, tell Tell, retention Retention) error {
	release, err := a.take(ctx)
	if err != nil {
		return err
	}
	defer release()
	defer a.forget()
	if _, err := a.make(ctx, reason, source, tell); err != nil {
		return err
	}
	if err := a.prune(retention); err != nil {
		return err
	}
	if a.bucket == nil {
		return nil
	}
	if err := a.send(ctx, tell, retention); err != nil {
		return fmt.Errorf("copy to the storage: %w", err)
	}
	if err := a.pruneStorage(ctx, retention); err != nil {
		return fmt.Errorf("prune the storage: %w", err)
	}
	return nil
}

// prune removes from the disk what the retention no longer keeps.
func (a *Archives) prune(retention Retention) error {
	disk, err := a.local()
	if err != nil {
		return err
	}
	for _, name := range retention.Surplus(slices.Collect(maps.Keys(disk.sizes)), disk.pinned()) {
		if err := removeIfThere(a.path(name)); err != nil {
			return err
		}
	}
	return nil
}

// send copies the archives of the disk the storage lacks, but those it would prune at once, and the
// pins of the disk.
func (a *Archives) send(ctx context.Context, tell Tell, retention Retention) error {
	disk, err := a.local()
	if err != nil {
		return err
	}
	storage, err := a.listCopies(ctx)
	if err != nil {
		return err
	}
	missing := missingThere(disk, storage, retention)
	meter := &meter{ctx: ctx, step: stepSend, tell: tell}
	for _, name := range missing {
		meter.total += disk.sizes[name]
	}
	for _, name := range missing {
		if err := a.sendArchive(ctx, name, meter); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		storage.sizes[name] = disk.sizes[name]
	}
	return a.sendPins(ctx, disk, storage)
}

func missingThere(disk, storage copies, retention Retention) []string {
	all := maps.Clone(storage.sizes)
	maps.Copy(all, disk.sizes)
	pinned := storage.pinned()
	maps.Copy(pinned, disk.pinned())
	surplus := retention.Surplus(slices.Collect(maps.Keys(all)), pinned)
	var missing []string
	for _, name := range slices.Sorted(maps.Keys(disk.sizes)) {
		if _, there := storage.sizes[name]; !there && !slices.Contains(surplus, name) {
			missing = append(missing, name)
		}
	}
	return missing
}

func (a *Archives) sendArchive(ctx context.Context, name string, meter *meter) (err error) {
	file, err := os.Open(a.path(name))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	content, err := sealed.Seal(a.key, meter.reader(file))
	if err != nil {
		return err
	}
	return a.bucket.Put(ctx, name+sealedSuffix, content)
}

func (a *Archives) sendPins(ctx context.Context, disk, storage copies) error {
	for name, label := range disk.labels {
		_, there := storage.sizes[name]
		if current, pinned := storage.labels[name]; !there || pinned && current == label {
			continue
		}
		if err := a.bucket.Put(ctx, name+pinSuffix, strings.NewReader(label)); err != nil {
			return err
		}
	}
	return nil
}

// pruneStorage removes from the storage what its own list and pins no longer keep.
func (a *Archives) pruneStorage(ctx context.Context, retention Retention) error {
	storage, err := a.listCopies(ctx)
	if err != nil {
		return err
	}
	for _, name := range retention.Surplus(slices.Collect(maps.Keys(storage.sizes)), storage.pinned()) {
		if err := a.bucket.Remove(ctx, name+sealedSuffix); err != nil {
			return err
		}
	}
	return nil
}
