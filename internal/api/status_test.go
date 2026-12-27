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

func setupStatus(migrations []store.Migration) store.Status {
	return store.Status{
		SQLiteVersion: "3.50.0",
		DatabaseBytes: 4096,
		WALBytes:      512,
		Writes:        7,
		Groups:        3,
		MeanGroupSize: 2.5,
		CommitMedian:  1500 * time.Microsecond,
		CommitP99:     9 * time.Millisecond,
		SchemaVersion: 1,
		Epoch:         "e1",
		Migrations:    migrations,
	}
}

func setupStatusDocument(migrations string) string {
	return fmt.Sprintf(`{
		"version": {"version": %q, "commit": %q, "build_date": %q, "sqlite": "3.50.0"},
		"storage": {"database_bytes": 4096, "wal_bytes": 512, "writes": 7, "groups": 3, "mean_group_size": 2.5, "commit_median_ms": 1.5, "commit_p99_ms": 9},
		"schema": {"version": 1, "epoch": "e1", "migrations": %s}
	}`, version.Version, version.Commit, version.BuildDate, migrations)
}

func Test_server_version(t *testing.T) {
	handler, _ := setupAPI(t, Config{})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/version", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, fmt.Sprintf(`{"version": %q, "commit": %q, "build_date": %q}`, version.Version, version.Commit, version.BuildDate), rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
}

func Test_server_status(t *testing.T) {
	appliedAt := time.Date(2026, 1, 2, 5, 4, 5, 6_000_000, time.FixedZone("UTC+2", 2*3600))
	cases := []struct {
		name           string
		migrations     []store.Migration
		wantMigrations string
	}{
		{
			name:           "one applied migration, in UTC",
			migrations:     []store.Migration{{Number: 1, Title: "items", AppliedAt: appliedAt}},
			wantMigrations: `[{"component": "", "number": 1, "title": "items", "applied_at": "2026-01-02T03:04:05.006Z"}]`,
		},
		{
			name:           "no migration is an empty list",
			wantMigrations: `[]`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{State: fakeState{status: setupStatus(c.migrations)}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/status", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, setupStatusDocument(c.wantMigrations), rec.Body.String())
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		})
	}
}
