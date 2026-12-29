package archives

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/store"
)

const (
	spare = 64 << 20
	ample = disk.Reserve + spare
)

type fakeDisk struct {
	free  []uint64
	reads int
}

func setupDisk(free ...uint64) *fakeDisk {
	return &fakeDisk{free: free}
}

func (d *fakeDisk) set(free ...uint64) {
	d.free, d.reads = free, 0
}

func (d *fakeDisk) read(string) (uint64, bool, error) {
	i := min(d.reads, len(d.free)-1)
	d.reads++
	return d.free[i], true, nil
}

func setupRoomArchives(tb testing.TB, dir string, bucket Bucket, d *fakeDisk) *Archives {
	tb.Helper()
	a := setupArchives(tb, dir, bucket)
	a.room = disk.NewRoom(dir, d.read)
	return a
}

func setupRestoration(archive string) Restoration {
	return Restoration{Archive: archive, Open: store.Options{Logger: quiet}, Run: restoreRun()}
}

func Test_Archives_Make_full(t *testing.T) {
	cases := []struct {
		name        string
		free        []uint64
		snapshotErr error
		wantErr     error
		wantCopy    bool
	}{
		{name: "refused before the copy", free: []uint64{disk.Reserve}, wantErr: disk.ErrFull},
		{name: "refused at the plan, the copy removed", free: []uint64{math.MaxUint64, disk.Reserve},
			wantErr: disk.ErrFull, wantCopy: true},
		{name: "a write out of space", free: []uint64{ample},
			snapshotErr: fmt.Errorf("write the copy: %w", syscall.ENOSPC), wantErr: syscall.ENOSPC, wantCopy: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			setupFile(t, s, contents, "a.txt", "content a")
			copied := false
			source := setupSource(s, contents)
			if c.snapshotErr != nil {
				source.Snapshot = failingSnapshot(c.snapshotErr)
			}
			snapshot := source.Snapshot
			source.Snapshot = func(ctx context.Context, path string) error {
				copied = true
				return snapshot(ctx, path)
			}
			a := setupRoomArchives(t, dir, nil, setupDisk(c.free...))

			_, err := a.Make(t.Context(), Asked, source, nil)

			require.ErrorIs(t, err, c.wantErr)
			assert.Equal(t, c.wantCopy, copied)
			assert.Empty(t, archivesOf(t, dir))
		})
	}
}

func Test_Archives_Make_held(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, dir)
	contents := setupFiles(t, dir)
	setupFile(t, s, contents, "a.txt", "content a")
	a := setupRoomArchives(t, dir, nil, setupDisk(ample))
	hold, err := a.room.Take(spare)
	require.NoError(t, err)

	_, err = a.Make(t.Context(), Asked, setupSource(s, contents), nil)

	require.ErrorIs(t, err, disk.ErrFull)
	assert.Empty(t, archivesOf(t, dir))
	hold()
	setupMade(t, a, s, contents, Asked)
	assert.Len(t, archivesOf(t, dir), 1)
}

func Test_Archives_Room_released(t *testing.T) {
	cases := []struct {
		name    string
		wantErr bool
		run     func(t *testing.T, a *Archives, s *store.Store, contents *files.Dir, made string) error
	}{
		{name: "a make that succeeds", run: func(t *testing.T, a *Archives, s *store.Store, contents *files.Dir, made string) error {
			_, err := a.Make(t.Context(), Asked, setupSource(s, contents), nil)
			return err
		}},
		{name: "a make that fails", wantErr: true, run: func(t *testing.T, a *Archives, s *store.Store, contents *files.Dir, made string) error {
			source := setupSource(s, contents)
			source.Snapshot = failingSnapshot(errors.New("the disk is gone"))
			_, err := a.Make(t.Context(), Asked, source, nil)
			return err
		}},
		{name: "a restore that succeeds", run: func(t *testing.T, a *Archives, s *store.Store, contents *files.Dir, made string) error {
			return a.Restore(t.Context(), setupRestoration(made))
		}},
		{name: "a restore refused as damaged", wantErr: true, run: func(t *testing.T, a *Archives, s *store.Store, contents *files.Dir, made string) error {
			damaged := rewrite(t, filepath.Join(a.workDir, directory, made), func(entries []entry) []entry {
				return replaceDatabase(t, entries, []byte("not a database"))
			})
			return a.Restore(t.Context(), setupRestoration(damaged))
		}},
		{name: "a restore of a sealed archive", run: func(t *testing.T, a *Archives, s *store.Store, contents *files.Dir, made string) error {
			return a.Restore(t.Context(), setupRestoration(restoreFrom(t, "sealed", a.workDir, nil, made)))
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			setupFile(t, s, contents, "a.txt", "content a")
			setupArchiveRun(t, s)
			a := setupRoomArchives(t, dir, nil, setupDisk(ample))
			made := setupMade(t, a, s, contents, Asked)

			err := c.run(t, a, s, contents, made)

			if c.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			release, err := a.room.Take(spare)
			require.NoError(t, err)
			release()
		})
	}
}

func Test_Archives_Restore_full(t *testing.T) {
	cases := []struct {
		name    string
		from    string
		free    []uint64
		inPlace bool
	}{
		{name: "refused before the unpacking", from: "disk", free: []uint64{disk.Reserve}},
		{name: "refused before the fetch of an archive of the storage", from: "storage", free: []uint64{disk.Reserve}},
		{name: "refused in place for lack of room", from: "disk", free: []uint64{ample, ample, disk.Reserve}, inPlace: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			bucket := setupBucket()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			setupFile(t, s, contents, "a.txt", "content a")
			setupArchiveRun(t, s)
			d := setupDisk(ample)
			a := setupRoomArchives(t, dir, bucket, d)
			made := setupMade(t, a, s, contents, Asked)
			later := setupFile(t, s, contents, "b.txt", "content b")
			target := restoreFrom(t, c.from, dir, bucket, made)
			d.set(c.free...)
			var inPlace *Source
			if c.inPlace {
				source := setupSource(s, contents)
				inPlace = &source
			}
			restoration := setupRestoration(target)
			restoration.InPlace = inPlace

			err := a.Restore(t.Context(), restoration)

			require.ErrorIs(t, err, disk.ErrFull)
			assert.True(t, strings.HasPrefix(err.Error(), "disk_full"), err.Error())
			assert.NoDirExists(t, filepath.Join(dir, stagingDir))
			assert.NoDirExists(t, filepath.Join(dir, replacedDir))
			contentIDs, err := s.FileContents(t.Context())
			require.NoError(t, err)
			assert.Contains(t, contentIDs, later)
		})
	}
}

func Test_Archives_Nightly_full(t *testing.T) {
	dir := t.TempDir()
	bucket := setupBucket()
	s := setupStore(t, dir)
	contents := setupFiles(t, dir)
	setupFile(t, s, contents, "a.txt", "content a")
	d := setupDisk(ample)
	a := setupRoomArchives(t, dir, bucket, d)
	older := []string{agoName(10, Night), agoName(20, Night), agoName(30, Night)}
	for _, name := range older {
		placeArchive(t, dir, bucket, name, where{disk: true})
	}
	d.set(disk.Reserve)

	err := a.Nightly(t.Context(), Night, setupSource(s, contents), nil)

	require.ErrorIs(t, err, disk.ErrFull)
	assert.ElementsMatch(t, older, archivesOf(t, dir))
}
