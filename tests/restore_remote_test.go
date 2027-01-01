//go:build authdemo

package amer_test

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func Test_App_RestoreFromRemoteOnBlankInstance(t *testing.T) {
	options := setupDemoOptions(t)
	options.Archives = setupRestoreBucket(t)
	setupChanges(t, options, setupPut(t, "items",
		`{"fields":[{"name":"title","type":"text"},{"name":"cover","type":"file"}],"api":true}`))
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	content := pngBytes(t)
	code, body := call(t, admin, http.MethodPost, base+"/api/files?name=preuve.png", "", content)
	require.Equal(t, http.StatusCreated, code, body)
	fileID := fileIDOf(t, body)
	recordID := setupItem(t, base, admin, `{"title":"avant","cover":"`+fileID+`"}`)
	sourceEpoch := recoveryEpoch(t, base, admin)
	name := askArchive(t, base, admin)
	setupItem(t, base, admin, `{"title":"après"}`)
	require.NoError(t, stop())

	options.WorkDir = filepath.Join(t.TempDir(), "blank")
	_, err := os.Stat(options.WorkDir)
	require.True(t, os.IsNotExist(err))
	target, targetLogs := setupApp(t, options)
	listed, err := target.ListArchives(t.Context())
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, name, listed[0].Name)
	require.True(t, listed[0].OnStorage)
	require.False(t, listed[0].OnDisk)

	start := time.Now()
	require.NoError(t, target.Restore(t.Context(), name))
	t.Logf("restore=%s recovery_point_age=%s archive=%s", time.Since(start), time.Since(listed[0].MadeAt), name)
	restored, shutdown := startApp(t, target, targetLogs)
	client := setupDemoAs(t, restored, "demo-admin")
	require.Equal(t, []string{"avant"}, titlesOf(t, target))
	code, body = call(t, client, http.MethodGet, restored+"/api/table/items/"+recordID, "", "")
	require.Equal(t, http.StatusOK, code, body)
	require.Contains(t, body, fileID)
	code, body = call(t, client, http.MethodGet, restored+"/api/files/"+fileID, "", "")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, content, body)
	epoch := recoveryEpoch(t, restored, client)
	require.NotEqual(t, sourceEpoch, epoch)
	require.Contains(t, restoreStates(restored, client), "done")
	t.Logf("ready_and_verified=%s", time.Since(start))
	require.NoError(t, shutdown())

	reopened, reopenedLogs := setupApp(t, options)
	again, lastStop := startApp(t, reopened, reopenedLogs)
	require.Equal(t, epoch, recoveryEpoch(t, again, setupDemoAs(t, again, "demo-admin")))
	require.Equal(t, []string{"avant"}, titlesOf(t, reopened))
	require.NoError(t, lastStop())
}

func recoveryEpoch(t *testing.T, base string, client *http.Client) string {
	t.Helper()
	code, body := call(t, client, http.MethodGet, base+"/api/status", "", "")
	require.Equal(t, http.StatusOK, code, body)
	var status struct{ Schema struct{ Epoch string } }
	require.NoError(t, json.Unmarshal([]byte(body), &status))
	require.NotEmpty(t, status.Schema.Epoch)
	return status.Schema.Epoch
}

// setupRestoreBucket serves the S3 operations used by this small archive.
func setupRestoreBucket(t *testing.T) amer.Archives {
	t.Helper()
	var mu sync.Mutex
	objects := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		key := strings.TrimPrefix(r.URL.Path, "/archives/")
		switch {
		case r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2":
			_, _ = io.WriteString(w, "<ListBucketResult>")
			for name, content := range objects {
				_, _ = io.WriteString(w, "<Contents><Key>")
				_ = xml.EscapeText(w, []byte(name))
				_, _ = fmt.Fprintf(w, "</Key><Size>%d</Size></Contents>", len(content))
			}
			_, _ = io.WriteString(w, "<IsTruncated>false</IsTruncated></ListBucketResult>")
		case r.Method == http.MethodPut && key != r.URL.Path:
			content, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			objects[key] = content
		case r.Method == http.MethodGet && key != r.URL.Path:
			content, exists := objects[key]
			if !exists {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(content)
		default:
			http.Error(w, "unexpected S3 operation", http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(server.Close)
	return amer.Archives{Endpoint: server.URL, Bucket: "archives", Region: "us-east-1",
		Key: archiveKey, AccessKey: "access", SecretKey: "secret"}
}
