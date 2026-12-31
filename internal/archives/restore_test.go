package archives

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

func restoreRun() store.JobRecord {
	return store.JobRecord{ID: "restore-run", Job: jobs.RestoreJob, StartedAt: time.Now(),
		StartedBy: store.StartedByAdministrator, State: store.JobRunning}
}

func setupArchiveRun(tb testing.TB, s *store.Store) {
	tb.Helper()
	run := store.JobRecord{ID: "archive-run", Job: jobs.ArchiveJob, StartedAt: time.Now(),
		StartedBy: store.StartedBySchedule, State: store.JobRunning}
	require.NoError(tb, s.StartJobRun(tb.Context(), run))
}

func runsOf(tb testing.TB, s *store.Store, job string) []store.JobRecord {
	tb.Helper()
	runs, err := s.JobRuns(tb.Context())
	require.NoError(tb, err)
	var kept []store.JobRecord
	for _, run := range runs {
		if run.Job == job {
			kept = append(kept, run)
		}
	}
	return kept
}

func Test_Archives_Restore(t *testing.T) {
	cases := []struct {
		name    string
		from    string
		inPlace bool
	}{
		{name: "a name of the disk", from: "disk", inPlace: true},
		{name: "a name of the storage only", from: "storage", inPlace: true},
		{name: "a path in clear", from: "clear", inPlace: true},
		{name: "a path sealed", from: "sealed", inPlace: true},
		{name: "no restore archive without what is in place", from: "disk"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			bucket := setupBucket()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			a := setupArchives(t, dir, bucket)
			kept := setupFile(t, s, contents, "a.txt", "content a")
			setupArchiveRun(t, s)
			made := setupMade(t, a, s, contents, Asked)
			later := setupFile(t, s, contents, "b.txt", "content b")
			status, err := s.Status(t.Context())
			require.NoError(t, err)
			target := restoreFrom(t, c.from, dir, bucket, made)
			var inPlace *Source
			if c.inPlace {
				source := setupSource(s, contents)
				inPlace = &source
			}

			err = a.Restore(t.Context(), Restoration{Archive: target,
				Open: store.Options{Logger: quiet}, Run: restoreRun(), InPlace: inPlace})

			require.NoError(t, err)
			require.NoError(t, s.Close())
			require.NoError(t, Apply(dir))
			restored := setupStore(t, dir)
			after, err := restored.Status(t.Context())
			require.NoError(t, err)
			assert.NotEqual(t, status.Epoch, after.Epoch)
			contentIDs, err := restored.FileContents(t.Context())
			require.NoError(t, err)
			assert.Contains(t, contentIDs, kept)
			assert.NotContains(t, contentIDs, later)
			restoreRuns := runsOf(t, restored, jobs.RestoreJob)
			require.Len(t, restoreRuns, 1)
			assert.Equal(t, store.JobDone, restoreRuns[0].State)
			archiveRuns := runsOf(t, restored, jobs.ArchiveJob)
			require.Len(t, archiveRuns, 1)
			assert.Equal(t, store.JobDone, archiveRuns[0].State)
			reasons := map[string]int{}
			listing, err := setupArchives(t, dir, bucket).List(t.Context())
			require.NoError(t, err)
			for _, info := range listing.Archives {
				reasons[info.Reason]++
			}
			assert.Equal(t, c.inPlace, reasons[string(Restore)] == 1)
		})
	}
}

func restoreFrom(tb testing.TB, from, dir string, bucket *fakeBucket, name string) string {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join(dir, directory, name))
	require.NoError(tb, err)
	switch from {
	case "storage":
		bucket.objects[name+sealedSuffix] = sealBytes(tb, testKey, data)
		require.NoError(tb, os.Remove(filepath.Join(dir, directory, name)))
		return name
	case "clear":
		path := filepath.Join(tb.TempDir(), "copy.zip")
		require.NoError(tb, os.WriteFile(path, data, 0o600))
		return path
	case "sealed":
		path := filepath.Join(tb.TempDir(), "sealed.zip")
		require.NoError(tb, os.WriteFile(path, sealBytes(tb, testKey, data), 0o600))
		return path
	}
	return name
}

func Test_Archives_Restore_CancelBeforeReplace(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, dir)
	contents := setupFiles(t, dir)
	a := setupArchives(t, dir, setupBucket())
	name := setupMade(t, a, s, contents, Asked)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	err := a.Restore(ctx, Restoration{Archive: name, Open: store.Options{Logger: quiet},
		Run: restoreRun(), Tell: func(step string, _, _ int64) {
			if step == stepReplace {
				cancel()
			}
		}})

	require.ErrorIs(t, err, context.Canceled)
	assert.NoDirExists(t, filepath.Join(dir, replacedDir))
	assert.NoDirExists(t, filepath.Join(dir, stagingDir))
}
