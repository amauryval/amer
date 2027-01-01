//go:build authdemo

package amer_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/settings"
)

func settingsOf(t *testing.T, base string, client *http.Client) settings.Values {
	t.Helper()
	status, body := call(t, client, http.MethodGet, base+"/api/settings", "", "")
	require.Equal(t, http.StatusOK, status)
	var values settings.Values
	require.NoError(t, json.Unmarshal([]byte(body), &values))
	return values
}

func archiveNextAt(base string, client *http.Client) (time.Time, error) {
	resp, err := client.Get(base + "/api/archives")
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	var listing struct {
		NextAt *string `json:"next_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return time.Time{}, err
	}
	if listing.NextAt == nil {
		return time.Time{}, errors.New("no next archive")
	}
	next, err := time.Parse(time.RFC3339, *listing.NextAt)
	return next.Local(), err
}

func nextArchiveAt(t *testing.T, base string, client *http.Client) time.Time {
	t.Helper()
	next, err := archiveNextAt(base, client)
	require.NoError(t, err)
	return next
}

func Test_App_Settings_maxFile(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, _ := call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"max_file_mb":1}`)
	require.Equal(t, http.StatusOK, status)

	status, _ = call(t, admin, http.MethodPost, base+"/api/files?name=a.bin", "", strings.Repeat("a", 1<<20))
	assert.Equal(t, http.StatusCreated, status)
	status, _ = call(t, admin, http.MethodPost, base+"/api/files?name=a.bin", "", strings.Repeat("a", 1<<20+1))
	assert.Equal(t, http.StatusRequestEntityTooLarge, status)

	require.NoError(t, stop())
}

func Test_App_Settings_archiveAt(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, _ := call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"archive_at":"04:30"}`)
	require.Equal(t, http.StatusOK, status)
	next := nextArchiveAt(t, base, admin)
	assert.Equal(t, 4, next.Hour())
	assert.Equal(t, 30, next.Minute())
	assert.True(t, next.After(time.Now()))
	require.NoError(t, stop())

	app, logs = setupApp(t, options)
	base, stop = startApp(t, app, logs)
	admin = setupDemoAs(t, base, "demo-admin")

	assert.Equal(t, "04:30", settingsOf(t, base, admin).ArchiveAt)
	require.NoError(t, stop())
}

func Test_App_Settings_archiveEvery(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	sevenDays := func(before, next time.Time) bool {
		return !next.Before(before.AddDate(0, 0, 6)) && !next.After(before.AddDate(0, 0, 7))
	}

	before := nextArchiveAt(t, base, admin)
	status, _ := call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"archive_every":7}`)
	require.Equal(t, http.StatusOK, status)
	assert.True(t, before.Equal(nextArchiveAt(t, base, admin)))

	askArchive(t, base, admin)
	waitFor(t, func() bool {
		next, err := archiveNextAt(base, admin)
		return err == nil && sevenDays(before, next)
	})
	require.NoError(t, stop())

	app, logs = setupApp(t, options)
	base, stop = startApp(t, app, logs)
	admin = setupDemoAs(t, base, "demo-admin")

	assert.Equal(t, 7, settingsOf(t, base, admin).ArchiveEvery)
	assert.True(t, sevenDays(before, nextArchiveAt(t, base, admin)))
	require.NoError(t, stop())
}

func Test_App_Settings_restore(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, _ := call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"rate_limit":500,"tile_rate":2400,"archive_keep_others":8,"unheld_days":3,"job_history":30,"map_view":"8/48.85/2.35"}`)
	require.Equal(t, http.StatusOK, status)
	name := askArchive(t, base, admin)
	status, _ = call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"rate_limit":600,"tile_rate":3600,"archive_keep_others":10,"unheld_days":5,"job_history":40,"map_view":""}`)
	require.Equal(t, http.StatusOK, status)

	status, _ = call(t, admin, http.MethodPost, base+"/api/archives/"+name+"/restore", "", "")
	require.Equal(t, http.StatusNoContent, status)
	port := strings.TrimPrefix(base, "http://")
	waitFor(t, func() bool { return strings.Count(logs.String(), "address="+port+" ") == 2 })
	waitFor(t, func() bool { return answers(base) })
	admin = setupDemoAs(t, base, "demo-admin")

	restored := settingsOf(t, base, admin)
	assert.Equal(t, 500, restored.RateLimit)
	assert.Equal(t, 2400, restored.TileRate)
	assert.Equal(t, 8, restored.ArchiveKeepOthers)
	assert.Equal(t, 3, restored.UnheldDays)
	assert.Equal(t, 30, restored.JobHistory)
	assert.Equal(t, "8/48.85/2.35", restored.MapView)
	require.NoError(t, stop())
}

func Test_App_Settings_rateLimit(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, _ := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, _ := call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"rate_limit":60}`)
	require.Equal(t, http.StatusOK, status)
	var retryAfter string
	require.Eventually(t, func() bool {
		resp, err := admin.Get(base + "/api/version")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		retryAfter = resp.Header.Get("Retry-After")
		return resp.StatusCode == http.StatusTooManyRequests
	}, 10*time.Second, time.Millisecond)
	seconds, err := strconv.Atoi(retryAfter)
	require.NoError(t, err)
	assert.Positive(t, seconds)

	status, _ = call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"rate_limit":0}`)
	assert.Equal(t, http.StatusTooManyRequests, status)
}
