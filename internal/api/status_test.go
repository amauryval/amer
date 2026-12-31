package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/version"
)

const statusMaxBytes = 1 << 20

func setupStatus() store.Status {
	return store.Status{
		SQLiteVersion:    "3.50.0",
		DatabaseBytes:    4096,
		WALBytes:         512,
		Writes:           7,
		Groups:           3,
		MeanGroupSize:    2.5,
		CommitMedian:     1500 * time.Microsecond,
		CommitP99:        9 * time.Millisecond,
		WriterWaitMedian: time.Millisecond,
		WriterWaitP99:    7 * time.Millisecond,
		SchemaVersion:    1,
		Epoch:            "e1",
	}
}

func setupStatusDocument() string {
	return fmt.Sprintf(`{
		"version": {"version": %q, "commit": %q, "build_date": %q, "sqlite": "3.50.0"},
		"storage": {"database_bytes": 4096, "wal_bytes": 512, "writes": 7, "groups": 3, "mean_group_size": 2.5, "commit_median_ms": 1.5, "commit_p99_ms": 9, "writer_wait_median_ms": 1, "writer_wait_p99_ms": 7},
		"schema": {"version": 1, "epoch": "e1"},
		"files": {"max_bytes": %d},
		"realtime": {"connections": 0}
	}`, version.Version, version.Commit, version.BuildDate, statusMaxBytes)
}

func Test_server_version(t *testing.T) {
	handler, _ := setupAPI(t, Config{})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/version", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, fmt.Sprintf(`{"version": %q, "commit": %q, "build_date": %q}`, version.Version, version.Commit, version.BuildDate), rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
}

func Test_server_status(t *testing.T) {
	handler, _ := setupAPI(t, Config{State: fakeState{status: setupStatus()}, MaxFileBytes: bytesOf(statusMaxBytes)})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/status", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, setupStatusDocument(), rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
}
