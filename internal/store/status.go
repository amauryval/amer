package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"slices"
	"sync"
	"time"
)

const latencyWindow = 1000

// Status is the state of the storage.
type Status struct {
	SQLiteVersion    string
	DatabaseBytes    int64
	WALBytes         int64
	Writes           uint64
	Groups           uint64
	MeanGroupSize    float64
	CommitMedian     time.Duration
	CommitP99        time.Duration
	WriterWaitMedian time.Duration
	WriterWaitP99    time.Duration
	Epoch            string
	SchemaVersion    int
}

type stats struct {
	mu        sync.Mutex
	writes    uint64
	groups    uint64
	latencies [latencyWindow]time.Duration
	waits     [latencyWindow]time.Duration
	waited    uint64
}

func (s *stats) record(writes int, latency time.Duration) {
	if writes == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latencies[s.groups%latencyWindow] = latency
	s.groups++
	s.writes += uint64(writes)
}

// recordWaits keeps the time from submission to execution for successful writes.
func (s *stats) recordWaits(outcomes []outcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, result := range outcomes {
		if result.err == nil {
			s.waits[s.waited%latencyWindow] = result.wait
			s.waited++
		}
	}
}

func (s *stats) fill(status *Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status.Writes, status.Groups = s.writes, s.groups
	if s.groups == 0 {
		return
	}
	status.MeanGroupSize = float64(s.writes) / float64(s.groups)
	sorted := slices.Clone(s.latencies[:min(s.groups, latencyWindow)])
	slices.Sort(sorted)
	status.CommitMedian = percentile(sorted, 0.5)
	status.CommitP99 = percentile(sorted, 0.99)
	if s.waited > 0 {
		waits := slices.Clone(s.waits[:min(s.waited, latencyWindow)])
		slices.Sort(waits)
		status.WriterWaitMedian = percentile(waits, 0.5)
		status.WriterWaitP99 = percentile(waits, 0.99)
	}
}

func percentile(sorted []time.Duration, rank float64) time.Duration {
	return sorted[int(math.Ceil(rank*float64(len(sorted))))-1]
}

// Status reports the state of the storage.
func (s *Store) Status(ctx context.Context) (Status, error) {
	if s.isClosing() {
		return Status{}, ErrClosed
	}
	var status Status
	s.stats.fill(&status)
	if err := s.fillSchema(ctx, &status); err != nil {
		return Status{}, err
	}
	var err error
	if status.DatabaseBytes, err = fileSize(s.path); err != nil {
		return Status{}, err
	}
	if status.WALBytes, err = fileSize(s.path + "-wal"); err != nil {
		return Status{}, err
	}
	return status, nil
}

func (s *Store) fillSchema(ctx context.Context, status *Status) error {
	err := s.readers.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&status.SQLiteVersion)
	if err != nil {
		return fmt.Errorf("read the SQLite version: %w", err)
	}
	if status.Epoch, err = readMeta(ctx, s.readers, metaEpoch); err != nil {
		return err
	}
	status.SchemaVersion, err = readSchemaVersion(ctx, s.readers)
	return err
}

func fileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("measure %q: %w", path, err)
	}
	return info.Size(), nil
}
