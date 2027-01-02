package amer

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

var listeningAt = regexp.MustCompile(`msg=Listening address=(\S+)`)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type jobRun struct {
	State string `json:"state"`
	Error string `json:"error"`
}

func request(t *testing.T, client *http.Client, method, target, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	content, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp, string(content)
}

func setupDiskApp(t *testing.T, free *atomic.Uint64) (string, *http.Client) {
	t.Helper()
	provider := authtest.New(t, "admin")
	logs := &lockedBuffer{}
	app := New(Options{
		WorkDir: filepath.Join(t.TempDir(), "data"),
		Logger:  slog.New(slog.NewTextHandler(logs, nil)),
		Auth: Auth{
			Provider:     "pocketid",
			Issuer:       provider.URL(),
			Audience:     authtest.ClientID,
			ClientSecret: "secret",
			RedirectURL:  "http://127.0.0.1",
			CookieSecret: "0123456789abcdef0123456789abcdef",
		},
	})
	app.freeSpace = func(string) (uint64, bool, error) { return free.Load(), true, nil }

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		_ = app.Run(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	require.Eventually(t, func() bool { return listeningAt.MatchString(logs.String()) }, 5*time.Second, 5*time.Millisecond)
	base := "http://" + listeningAt.FindStringSubmatch(logs.String())[1]

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	admin := &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	start, _ := request(t, admin, http.MethodGet, base+"/api/auth/login?return_to=%2Fadmin%2F", "")
	require.Equal(t, http.StatusFound, start.StatusCode)
	authorize, _ := request(t, admin, http.MethodGet, start.Header.Get("Location"), "")
	require.Equal(t, http.StatusFound, authorize.StatusCode)
	target, err := url.Parse(authorize.Header.Get("Location"))
	require.NoError(t, err)
	callback, _ := request(t, admin, http.MethodGet, base+target.RequestURI(), "")
	require.Equal(t, http.StatusFound, callback.StatusCode)

	return base, admin
}

func archiveRuns(base string, client *http.Client) []jobRun {
	resp, err := client.Get(base + "/api/jobs")
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	var listing struct {
		Jobs []struct {
			Name string   `json:"name"`
			Runs []jobRun `json:"runs"`
		} `json:"jobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return nil
	}
	var runs []jobRun
	for _, job := range listing.Jobs {
		if job.Name == jobs.ArchiveJob {
			runs = append(runs, job.Runs...)
		}
	}
	return runs
}

func waitForArchiveRun(t *testing.T, base string, client *http.Client, state, errorPrefix string) {
	t.Helper()
	require.Eventually(t, func() bool {
		for _, run := range archiveRuns(base, client) {
			if run.State == state && strings.HasPrefix(run.Error, errorPrefix) {
				return true
			}
		}
		return false
	}, 10*time.Second, 10*time.Millisecond)
}

func Test_App_Run_diskFull(t *testing.T) {
	var free atomic.Uint64
	free.Store(1 << 30)
	base, admin := setupDiskApp(t, &free)

	resp, body := request(t, admin, http.MethodPost, base+"/api/files?name=a.bin", "a")
	require.Equal(t, http.StatusInsufficientStorage, resp.StatusCode)
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &problem))
	assert.Equal(t, "disk_full", problem.Code)

	resp, _ = request(t, admin, http.MethodPost, base+"/api/archives", "")
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	waitForArchiveRun(t, base, admin, string(store.JobFailed), "disk_full")

	free.Store(10 << 30)
	resp, _ = request(t, admin, http.MethodPost, base+"/api/files?name=a.bin", "a")
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	resp, _ = request(t, admin, http.MethodPost, base+"/api/archives", "")
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	waitForArchiveRun(t, base, admin, string(store.JobDone), "")
}
