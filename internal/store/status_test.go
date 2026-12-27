package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_Status(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	const writes = 5
	for range writes {
		setupCreate(t, s, "items", Record{"title": "a"})
	}
	status, err := s.Status(context.Background())
	require.NoError(t, err)
	assert.Equal(t, uint64(writes), status.Writes)
	assert.Equal(t, uint64(writes), status.Groups)
	assert.Equal(t, 1.0, status.MeanGroupSize)
	assert.Positive(t, status.CommitMedian)
	assert.GreaterOrEqual(t, status.CommitP99, status.CommitMedian)
	assert.Positive(t, status.DatabaseBytes)
	assert.Equal(t, 3, status.SchemaVersion)

	require.Len(t, status.Migrations, 3)
	for i, m := range status.Migrations {
		assert.Equal(t, 3-i, m.Number)
		assert.Empty(t, m.Component)
		assert.Equal(t, "step", m.Title)
		assert.WithinDuration(t, time.Now(), m.AppliedAt, time.Minute)
	}
}

func Test_percentile(t *testing.T) {
	cases := []struct {
		name  string
		count int
		rank  float64
		want  time.Duration
	}{
		{name: "the median of one value", count: 1, rank: 0.5, want: 1},
		{name: "the p99 of one value", count: 1, rank: 0.99, want: 1},
		{name: "the median of two values", count: 2, rank: 0.5, want: 1},
		{name: "the p99 of two values", count: 2, rank: 0.99, want: 2},
		{name: "the median of a hundred values", count: 100, rank: 0.5, want: 50},
		{name: "the p99 of a hundred values", count: 100, rank: 0.99, want: 99},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, percentile(setupDurations(c.count), c.rank))
		})
	}
}

func setupDurations(n int) []time.Duration {
	durations := make([]time.Duration, n)
	for i := range durations {
		durations[i] = time.Duration(i + 1)
	}
	return durations
}
