package archives

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

// Info is one archive, on the disk, on the storage or both.
type Info struct {
	Name   string
	MadeAt time.Time
	// Reason is night, asked, restore or change.
	Reason string
	// Bytes is the size on the disk, else that of the encrypted copy.
	Bytes                         int64
	Pinned                        bool
	Label                         string
	OnDisk                        bool
	OnStorage                     bool
	pinnedOnDisk, pinnedOnStorage bool
}

// Listing is the archives, latest first.
type Listing struct {
	Archives []Info
	// Storage reports that one is set, StorageError that it could not be read.
	Storage      bool
	StorageError bool
}

// local is what the directory holds.
func (a *Archives) local() (copies, error) {
	held := copies{sizes: map[string]int64{}, labels: map[string]string{}}
	entries, err := os.ReadDir(a.dir)
	if err != nil {
		return held, fmt.Errorf("list the archives: %w", err)
	}
	for _, entry := range entries {
		if isName(entry.Name()) {
			info, err := entry.Info()
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return held, fmt.Errorf("list the archives: %w", err)
			}
			held.sizes[entry.Name()] = info.Size()
		}
		if name, ok := strings.CutSuffix(entry.Name(), pinSuffix); ok && isName(name) {
			label, err := os.ReadFile(a.path(entry.Name()))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return held, fmt.Errorf("read the pin of %s: %w", name, err)
			}
			held.labels[name] = string(label)
		}
	}
	return held, nil
}

// List tells the archives; a storage that cannot be read is said and the disk listed all the same.
func (a *Archives) List(ctx context.Context) (Listing, error) {
	listing := Listing{Archives: []Info{}, Storage: a.bucket != nil}
	disk, err := a.local()
	if err != nil {
		return listing, err
	}
	var storage copies
	if a.bucket != nil {
		held, err := a.recentCopies(ctx)
		if listing.StorageError = err != nil; !listing.StorageError {
			storage = held
		}
	}
	names := map[string]bool{}
	for name := range maps.Keys(disk.sizes) {
		names[name] = true
	}
	for name := range maps.Keys(storage.sizes) {
		names[name] = true
	}
	for text := range names {
		listing.Archives = append(listing.Archives, describe(text, disk, storage))
	}
	slices.SortFunc(listing.Archives, func(x, y Info) int {
		first, _ := ParseName(x.Name)
		second, _ := ParseName(y.Name)
		return latestFirst(first, second)
	})
	return listing, nil
}

// describe merges what the disk and the storage say of an archive, the disk winning.
func describe(text string, disk, storage copies) Info {
	name, _ := ParseName(text)
	info := Info{Name: text, MadeAt: name.MadeAt, Reason: string(name.Reason)}
	info.Bytes, info.OnStorage = storage.sizes[text]
	info.Label, info.pinnedOnStorage = storage.labels[text]
	info.Pinned = info.pinnedOnStorage
	if size, ok := disk.sizes[text]; ok {
		info.Bytes, info.OnDisk = size, true
	}
	if label, ok := disk.labels[text]; ok {
		info.Label, info.Pinned, info.pinnedOnDisk = label, true, true
	}
	return info
}

// Surplus applies rotation to each destination's inventory and pins.
func (l Listing) Surplus(policy Retention) (disk, storage []string) {
	var local, remote []string
	localPins, remotePins := map[string]bool{}, map[string]bool{}
	for _, archive := range l.Archives {
		if archive.OnDisk {
			local = append(local, archive.Name)
			localPins[archive.Name] = archive.pinnedOnDisk
		}
		if archive.OnStorage {
			remote = append(remote, archive.Name)
			remotePins[archive.Name] = archive.pinnedOnStorage
		}
	}
	return policy.Surplus(local, localPins), policy.Surplus(remote, remotePins)
}
