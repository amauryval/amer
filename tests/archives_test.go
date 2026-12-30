package amer_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

const archiveKey = "0123456789abcdef0123456789abcdef"

type archiveRow struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
	OnDisk bool   `json:"on_disk"`
}

func waitFor(t *testing.T, ready func() bool) {
	t.Helper()
	require.Eventually(t, ready, 10*time.Second, 10*time.Millisecond)
}

func archivesListed(base string, client *http.Client) []archiveRow {
	resp, err := client.Get(base + "/api/archives")
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	var listing struct {
		Archives []archiveRow `json:"archives"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return nil
	}
	return listing.Archives
}

func askArchive(t *testing.T, base string, client *http.Client) string {
	t.Helper()
	status, _ := call(t, client, http.MethodPost, base+"/api/archives", "", "")
	require.Equal(t, http.StatusNoContent, status)
	var name string
	waitFor(t, func() bool {
		for _, archive := range archivesListed(base, client) {
			if archive.Reason == "asked" {
				name = archive.Name
			}
		}
		return name != ""
	})
	return name
}

func setupArchived(t *testing.T) (amer.Options, string, string) {
	t.Helper()
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	require.NoError(t, app.Write(t.Context(), func(tx *amer.Tx) error {
		_, err := tx.Create("items", amer.Record{"title": "a"})
		return err
	}))
	client := setupAdmin(t, base)
	name := askArchive(t, base, client)
	status, content := call(t, client, http.MethodGet, base+"/api/archives/"+name+"/content", "", "")
	require.Equal(t, http.StatusOK, status)
	copied := filepath.Join(t.TempDir(), name+".zip")
	require.NoError(t, os.WriteFile(copied, []byte(content), 0o600))
	require.NoError(t, stop())

	return options, name, copied
}

func setupStorage(t *testing.T) amer.Archives {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	return amer.Archives{Endpoint: server.URL, Bucket: "archives", Region: "us-east-1", Key: archiveKey,
		AccessKey: "access", SecretKey: "secret"}
}

func Test_App_ListArchives(t *testing.T) {
	cases := []struct {
		name    string
		broken  bool
		wantErr bool
	}{
		{name: "the disk alone"},
		{name: "a storage that cannot be read: the disk listed, with an error", broken: true, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options, name, _ := setupArchived(t)
			if c.broken {
				options.Archives = setupStorage(t)
			}
			app, _ := setupApp(t, options)

			listed, err := app.ListArchives(t.Context())

			if c.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.Len(t, listed, 1)
			assert.Equal(t, name, listed[0].Name)
			assert.True(t, listed[0].OnDisk)
			assert.False(t, listed[0].OnStorage)
		})
	}
}
