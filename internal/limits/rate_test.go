package limits

import (
	"maps"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type arrival struct {
	after time.Duration
	key   string
}

func Test_limiter_forget(t *testing.T) {
	cases := []struct {
		name     string
		arrivals []arrival
		want     []string
	}{
		{name: "a bucket idle for a minute is dropped at the next request", arrivals: []arrival{
			{key: "a"},
			{after: time.Minute, key: "b"},
		}, want: []string{"b"}},
		{name: "a bucket idle for less than a minute is kept", arrivals: []arrival{
			{key: "a"},
			{after: 59 * time.Second, key: "b"},
		}, want: []string{"a", "b"}},
		{name: "a bucket used within the minute is kept", arrivals: []arrival{
			{key: "a"},
			{after: 30 * time.Second, key: "a"},
			{after: 30 * time.Second, key: "b"},
		}, want: []string{"a", "b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := setupClock()
			l := newLimiter(func() int { return 60 }, clock.Now)
			for _, a := range c.arrivals {
				clock.now = clock.now.Add(a.after)
				l.take(a.key)
			}
			assert.Equal(t, c.want, slices.Sorted(maps.Keys(l.buckets)))
		})
	}
}

func Test_limiter_makeRoom(t *testing.T) {
	clock := setupClock()
	l := newLimiter(func() int { return 60 }, clock.Now)
	for i := range maxBuckets {
		l.take(strconv.Itoa(i))
	}
	require.Len(t, l.buckets, maxBuckets)

	_, ok := l.take("newest")
	require.True(t, ok)
	assert.Len(t, l.buckets, maxBuckets)
	assert.Equal(t, float64(59), l.buckets["newest"].tokens)
}
