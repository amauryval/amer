//go:build authdemo

package amer_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type loadOperation struct {
	name, method, path, body  string
	clients, requests, status int
}

// Run explicitly because this starts a local HTTP server and measures the host.
func Test_App_MixedLoad(t *testing.T) {
	if os.Getenv("AMER_MIXED_LOAD") != "1" {
		t.Skip("set AMER_MIXED_LOAD=1 to measure local HTTP latency")
	}
	write := loadOperation{"write", "POST", "/api/table/bibliotheques", `{"nom":"Mesure %d %d","emplacement":{"type":"Point","coordinates":[2.35,48.85]}}`, 16, 40, 201}
	for _, mixed := range []bool{false, true} {
		t.Run(fmt.Sprintf("mixed=%t", mixed), func(t *testing.T) {
			options := setupDemoOptions(t)
			options.Demo = true
			setupDuckDB(t, options.WorkDir)
			app, logs := setupApp(t, options)
			base, stop := startApp(t, app, logs)
			admin := setupDemoAs(t, base, "demo-admin")
			code, body := call(t, admin, http.MethodPatch, base+"/api/settings", "", `{"rate_limit":0}`)
			require.Equal(t, http.StatusOK, code, body)
			tile := "/api/table/bibliotheques/tiles/emplacement/0/0/0"
			code, _ = call(t, admin, http.MethodGet, base+tile, "", "")
			require.Equal(t, http.StatusOK, code)

			operations := []loadOperation{write}
			if mixed {
				operations = append(operations,
					loadOperation{"search", "GET", "/api/table/bibliotheques?search=introuvable", "", 4, 80, 200},
					loadOperation{"export", "GET", "/api/table/bibliotheques/export?format=csv", "", 1, 120, 200},
					loadOperation{"tile", "GET", tile, "", 4, 30, 200})
			}
			start := make(chan struct{})
			done := make(chan loadResult, 32)
			workers := 0
			for i, op := range operations {
				for worker := range op.clients {
					workers++
					go func() {
						<-start
						done <- runLoad(t, admin, base, i, worker, op)
					}()
				}
			}
			samples := make([][]time.Duration, len(operations))
			begin := time.Now()
			close(start)
			var failures []error
			for range workers {
				result := <-done
				samples[result.operation] = append(samples[result.operation], result.samples...)
				if result.err != nil {
					failures = append(failures, result.err)
				}
			}
			require.Empty(t, failures)
			t.Logf("elapsed=%s", time.Since(begin))
			for i, op := range operations {
				values := samples[i]
				slices.Sort(values)
				t.Logf("%s n=%d p50=%s p95=%s p99=%s", op.name, len(values),
					values[(len(values)*50-1)/100], values[(len(values)*95-1)/100], values[(len(values)*99-1)/100])
			}
			code, body = call(t, admin, http.MethodGet, base+"/api/status", "", "")
			require.Equal(t, http.StatusOK, code)
			var status struct{ Storage json.RawMessage }
			require.NoError(t, json.Unmarshal([]byte(body), &status))
			t.Logf("storage=%s", status.Storage)
			require.NoError(t, stop())
		})
	}
}

type loadResult struct {
	operation int
	samples   []time.Duration
	err       error
}

func runLoad(t *testing.T, client *http.Client, base string, at, worker int, op loadOperation) loadResult {
	result := loadResult{operation: at}
	for request := range op.requests {
		body := op.body
		if body != "" {
			body = fmt.Sprintf(body, worker, request)
		}
		req, err := http.NewRequestWithContext(t.Context(), op.method, base+op.path, strings.NewReader(body))
		if err != nil {
			result.err = err
			break
		}
		asPage(req)
		req.Header.Set("Content-Type", "application/json")
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			result.err = err
			break
		}
		if resp.StatusCode != op.status {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			result.err = fmt.Errorf("%s: HTTP %d: %s", op.name, resp.StatusCode, body)
			break
		}
		bytes, readErr := io.Copy(io.Discard, resp.Body)
		closeErr := resp.Body.Close()
		if readErr != nil || closeErr != nil || resp.StatusCode != op.status || bytes == 0 {
			result.err = fmt.Errorf("%s: HTTP %d (%d bytes), read %v, close %v", op.name, resp.StatusCode, bytes, readErr, closeErr)
			break
		}
		result.samples = append(result.samples, time.Since(start))
	}
	return result
}
