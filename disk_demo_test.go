//go:build authdemo

package amer_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

func Test_App_Run_diskFull(t *testing.T) {
	var free atomic.Uint64
	free.Store(1 << 30)
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	amer.SetFreeSpace(app, func(string) (uint64, bool, error) { return free.Load(), true, nil })
	base, _ := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, body := call(t, admin, http.MethodPost, base+"/api/files?name=a.bin", "", "a")
	require.Equal(t, http.StatusInsufficientStorage, status)
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &problem))
	assert.Equal(t, "disk_full", problem.Code)

	status, _ = call(t, admin, http.MethodPost, base+"/api/archives", "", "")
	require.Equal(t, http.StatusNoContent, status)
	waitFor(t, func() bool {
		for _, run := range runsOfJob(base, admin, jobs.ArchiveJob) {
			if run.State == string(store.JobFailed) && strings.HasPrefix(run.Error, "disk_full") {
				return true
			}
		}
		return false
	})

	free.Store(10 << 30)
	status, _ = call(t, admin, http.MethodPost, base+"/api/files?name=a.bin", "", "a")
	assert.Equal(t, http.StatusCreated, status)
	assert.NotEmpty(t, askArchive(t, base, admin))
}
