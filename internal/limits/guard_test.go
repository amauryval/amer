package limits

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const undeclaredWarning = "TRUSTED_PROXY is not set"

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func setupClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)}
}

func setupProxies(t *testing.T, declared ...string) Proxies {
	t.Helper()
	proxies, err := ParseProxies(declared)
	require.NoError(t, err)
	return proxies
}

func setupRequest(remote string, forwarded ...string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/ws", nil)
	r.RemoteAddr = remote
	for _, line := range forwarded {
		r.Header.Add("X-Forwarded-For", line)
	}
	return r
}

func setupSockets(t *testing.T, g *Guard, key string, n int) []func() {
	t.Helper()
	releases := make([]func(), 0, n)
	for range n {
		release, ok := g.Socket(key)
		require.True(t, ok)
		releases = append(releases, release)
	}
	return releases
}

func Test_Guard_Visitor(t *testing.T) {
	cases := []struct {
		name         string
		proxies      []string
		remote       string
		forwarded    []string
		want         string
		wantWarnings int
	}{
		{name: "the address of the connection", remote: "1.2.3.4:5", want: "1.2.3.4"},
		{name: "an IPv4-mapped IPv6 address", remote: "[::ffff:1.2.3.4]:5", want: "1.2.3.4"},
		{name: "an IPv6 address counts by its /64", remote: "[2001:db8:1:2:3::4]:5", want: "2001:db8:1:2::/64"},
		{name: "another address of the same /64", remote: "[2001:db8:1:2:ffff::9]:5", want: "2001:db8:1:2::/64"},
		{name: "an address of another /64", remote: "[2001:db8:1:3::4]:5", want: "2001:db8:1:3::/64"},
		{name: "a connection without an address", remote: "@", want: "@"},
		{name: "a header from a public sender is ignored", remote: "1.2.3.4:5", forwarded: []string{"9.9.9.9"}, want: "1.2.3.4"},
		{name: "a header from a loopback sender is ignored and warned once", remote: "127.0.0.1:5", forwarded: []string{"9.9.9.9"}, want: "127.0.0.1", wantWarnings: 1},
		{name: "a header from a 10.x sender is ignored and warned once", remote: "10.1.1.1:5", forwarded: []string{"9.9.9.9"}, want: "10.1.1.1", wantWarnings: 1},
		{name: "a header from a 192.168.x sender is ignored and warned once", remote: "192.168.1.1:5", forwarded: []string{"9.9.9.9"}, want: "192.168.1.1", wantWarnings: 1},
		{name: "a header from an IPv6 loopback sender is ignored and warned once", remote: "[::1]:5", forwarded: []string{"9.9.9.9"}, want: "::/64", wantWarnings: 1},
		{name: "a header from an IPv6 private sender is ignored and warned once", remote: "[fd00::1]:5", forwarded: []string{"9.9.9.9"}, want: "fd00::/64", wantWarnings: 1},
		{name: "a private sender without a header is not warned", remote: "10.1.1.1:5", want: "10.1.1.1"},
		{name: "a forwarded address of a declared proxy", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"1.1.1.1"}, want: "1.1.1.1"},
		{name: "a forged left part is ignored", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"6.6.6.6, 1.1.1.1"}, want: "1.1.1.1"},
		{name: "a chain of proxies", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"1.1.1.1, 10.0.0.2"}, want: "1.1.1.1"},
		{name: "a chain of proxies split in two header lines", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"1.1.1.1", "10.0.0.2"}, want: "1.1.1.1"},
		{name: "two header lines are read from the last", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"1.1.1.1", "2.2.2.2"}, want: "2.2.2.2"},
		{name: "only declared proxies forwarded", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"10.0.0.3, 10.0.0.2"}, want: "10.0.0.3"},
		{name: "an unreadable entry stops the walk", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"1.1.1.1, garbage"}, want: "10.0.0.1"},
		{name: "an unreadable entry behind a proxy stops it after that proxy", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"1.1.1.1, garbage, 10.0.0.2"}, want: "10.0.0.2"},
		{name: "an empty header", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{""}, want: "10.0.0.1"},
		{name: "an IPv4-mapped entry", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"::ffff:1.1.1.1"}, want: "1.1.1.1"},
		{name: "an IPv6 entry counts by its /64", proxies: []string{"10.0.0.0/8"}, remote: "10.0.0.1:5", forwarded: []string{"2001:db8:1:2:3::4"}, want: "2001:db8:1:2::/64"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			logs := &bytes.Buffer{}
			g := NewGuard(Config{Proxies: setupProxies(t, c.proxies...), Logger: slog.New(slog.NewTextHandler(logs, nil))})
			for range 3 {
				assert.Equal(t, c.want, g.Visitor(setupRequest(c.remote, c.forwarded...)))
			}
			assert.Equal(t, c.wantWarnings, strings.Count(logs.String(), undeclaredWarning))
		})
	}
}

type step struct {
	after  time.Duration
	rate   int
	key    string
	times  int
	wantOK bool
	wait   time.Duration
}

func Test_Guard_Request(t *testing.T) {
	cases := []struct {
		name  string
		unset bool
		steps []step
	}{
		{name: "60 pass at one instant, the 61st waits a second", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{rate: 60, key: "a", times: 1, wait: time.Second},
		}},
		{name: "after a second exactly one more passes", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{after: time.Second, rate: 60, key: "a", times: 1, wantOK: true},
			{rate: 60, key: "a", times: 1, wait: time.Second},
		}},
		{name: "an idle time gives a minute of requests, no more", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{after: 10 * time.Minute, rate: 60, key: "a", times: 60, wantOK: true},
			{rate: 60, key: "a", times: 1, wait: time.Second},
		}},
		{name: "another key is not affected", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{rate: 60, key: "b", times: 60, wantOK: true},
			{rate: 60, key: "a", times: 1, wait: time.Second},
		}},
		{name: "a rate of 0 never refuses", steps: []step{
			{rate: 0, key: "a", times: 100, wantOK: true},
		}},
		{name: "no rate never refuses", unset: true, steps: []step{
			{key: "a", times: 100, wantOK: true},
		}},
		{name: "lowered from 120 to 60, the tokens are capped", steps: []step{
			{rate: 120, key: "a", times: 1, wantOK: true},
			{rate: 60, key: "a", times: 60, wantOK: true},
			{rate: 60, key: "a", times: 1, wait: time.Second},
		}},
		{name: "raised from 60 to 120, more come back sooner", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{after: time.Second, rate: 120, key: "a", times: 2, wantOK: true},
			{rate: 120, key: "a", times: 1, wait: 500 * time.Millisecond},
		}},
		{name: "back from a rate of 0 to 60, the count starts full", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{rate: 0, key: "a", times: 1, wantOK: true},
			{rate: 60, key: "a", times: 60, wantOK: true},
			{rate: 60, key: "a", times: 1, wait: time.Second},
		}},
		{name: "a clock going back gives no token", steps: []step{
			{rate: 60, key: "a", times: 60, wantOK: true},
			{after: -time.Minute, rate: 60, key: "a", times: 1, wait: time.Second},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := setupClock()
			var rate int
			config := Config{Rate: func() int { return rate }, Now: clock.Now}
			if c.unset {
				config.Rate = nil
			}
			g := NewGuard(config)
			for _, s := range c.steps {
				clock.now = clock.now.Add(s.after)
				rate = s.rate
				for range s.times {
					wait, ok := g.Request(s.key)
					require.Equal(t, s.wantOK, ok)
					if !ok {
						assert.InDelta(t, float64(s.wait), float64(wait), float64(time.Millisecond))
					}
				}
			}
		})
	}
}

func Test_Guard_Tile(t *testing.T) {
	cases := []struct {
		name     string
		rate     int
		requests int
		steps    []step
	}{
		{name: "1200 pass at one instant, the 1201st waits 50 milliseconds", rate: 60, steps: []step{
			{key: "a", times: 1200, wantOK: true},
			{key: "a", times: 1, wait: 50 * time.Millisecond},
		}},
		{name: "a rate of 0 does not lift it", rate: 0, steps: []step{
			{key: "a", times: 1200, wantOK: true},
			{key: "a", times: 1, wait: 50 * time.Millisecond},
		}},
		{name: "the requests of the API are not counted", rate: 60, requests: 60, steps: []step{
			{key: "a", times: 1200, wantOK: true},
			{key: "a", times: 1, wait: 50 * time.Millisecond},
		}},
		{name: "another key is not affected", rate: 60, steps: []step{
			{key: "a", times: 1200, wantOK: true},
			{key: "b", times: 1200, wantOK: true},
			{key: "a", times: 1, wait: 50 * time.Millisecond},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := setupClock()
			g := NewGuard(Config{Rate: func() int { return c.rate }, Now: clock.Now})
			for range c.requests {
				g.Request("a")
			}
			for _, s := range c.steps {
				for range s.times {
					wait, ok := g.Tile(s.key)
					require.Equal(t, s.wantOK, ok)
					if !ok {
						assert.InDelta(t, float64(s.wait), float64(wait), float64(time.Millisecond))
					}
				}
			}
		})
	}
}

func Test_Guard_Socket(t *testing.T) {
	t.Run("a connection beyond the limit is refused, another key accepted", func(t *testing.T) {
		g := NewGuard(Config{})
		setupSockets(t, g, "a", socketsPerKey)
		_, ok := g.Socket("a")
		assert.False(t, ok)
		_, ok = g.Socket("b")
		assert.True(t, ok)
	})
	t.Run("a release lets one more in", func(t *testing.T) {
		g := NewGuard(Config{})
		releases := setupSockets(t, g, "a", socketsPerKey)
		releases[0]()
		_, ok := g.Socket("a")
		assert.True(t, ok)
		_, ok = g.Socket("a")
		assert.False(t, ok)
	})
	t.Run("all released leaves nothing held", func(t *testing.T) {
		g := NewGuard(Config{})
		for _, release := range setupSockets(t, g, "a", socketsPerKey) {
			release()
		}
		assert.Empty(t, g.sockets)
	})
}

func Test_Guard_Concurrency(t *testing.T) {
	clock := setupClock()
	g := NewGuard(Config{Rate: func() int { return 60 }, Now: clock.Now})
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 20 {
				if release, ok := g.Socket("a"); ok {
					release()
				}
				g.Request("a")
			}
		})
	}
	wg.Wait()
	assert.Empty(t, g.sockets)
}
