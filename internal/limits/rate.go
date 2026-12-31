// Package limits bounds what one visitor's address may ask of an instance.
package limits

import (
	"sync"
	"time"
)

const (
	// maxBuckets bounds the memory a flood of distinct addresses can take.
	maxBuckets = 100_000
	// refill is the time an empty bucket takes to be full again, whatever the rate.
	refill = time.Minute
)

type bucket struct {
	tokens float64
	at     time.Time
}

// limiter is a token bucket per key, refilled continuously, holding a minute of requests.
type limiter struct {
	rate func() int // requests a minute, 0 for no limit
	now  func() time.Time

	mu      sync.Mutex
	buckets map[string]bucket
	swept   time.Time
}

func newLimiter(rate func() int, now func() time.Time) *limiter {
	return &limiter{rate: rate, now: now, buckets: map[string]bucket{}}
}

// take takes one request of the key, or tells how long until one is given back.
func (l *limiter) take(key string) (wait time.Duration, ok bool) {
	return l.ask(key, 1)
}

// peek tells what take would answer, taking nothing.
func (l *limiter) peek(key string) (wait time.Duration, ok bool) {
	return l.ask(key, 0)
}

func (l *limiter) ask(key string, spent float64) (wait time.Duration, ok bool) {
	rate := float64(l.rate())
	l.mu.Lock()
	defer l.mu.Unlock()
	if rate <= 0 {
		clear(l.buckets)
		return 0, true
	}
	now := l.now()
	l.forget(now)
	b, known := l.buckets[key]
	if !known {
		l.makeRoom()
		b = bucket{tokens: rate, at: now}
	}
	elapsed := max(now.Sub(b.at), 0)
	b.tokens, b.at = min(rate, b.tokens+elapsed.Seconds()*rate/refill.Seconds()), now
	if b.tokens < 1 {
		l.buckets[key] = b
		return time.Duration((1 - b.tokens) / rate * float64(refill)), false
	}
	b.tokens -= spent
	l.buckets[key] = b
	return 0, true
}

// forget drops, once a minute, the buckets full again: a minute without a request fills any.
func (l *limiter) forget(now time.Time) {
	if now.Sub(l.swept) < refill {
		return
	}
	l.swept = now
	for key, b := range l.buckets {
		if now.Sub(b.at) >= refill {
			delete(l.buckets, key)
		}
	}
}

// makeRoom drops any bucket once there are too many.
func (l *limiter) makeRoom() {
	for key := range l.buckets {
		if len(l.buckets) < maxBuckets {
			return
		}
		delete(l.buckets, key)
	}
}
