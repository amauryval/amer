package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer"
)

var archiveMadeAt = time.Date(2026, time.January, 10, 8, 0, 0, 0, time.Local)

func Test_archiveLine(t *testing.T) {
	cases := []struct {
		name    string
		archive amer.Archive
		want    string
	}{
		{name: "on the disk", archive: amer.Archive{Name: "a", MadeAt: archiveMadeAt, Bytes: 12, OnDisk: true},
			want: "a  2026-01-10 08:00:00  12 bytes  disk"},
		{name: "on the disk and the storage", archive: amer.Archive{Name: "a", MadeAt: archiveMadeAt, Bytes: 12,
			OnDisk: true, OnStorage: true}, want: "a  2026-01-10 08:00:00  12 bytes  disk+storage"},
		{name: "on the storage, pinned with a label", archive: amer.Archive{Name: "a", MadeAt: archiveMadeAt, Bytes: 12,
			OnStorage: true, Pinned: true, Label: "kept"}, want: `a  2026-01-10 08:00:00  12 bytes  storage  pinned "kept"`},
		{name: "pinned without label", archive: amer.Archive{Name: "a", MadeAt: archiveMadeAt, Bytes: 12,
			OnDisk: true, Pinned: true}, want: `a  2026-01-10 08:00:00  12 bytes  disk  pinned ""`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, archiveLine(c.archive))
		})
	}
}

func Test_listArchives(t *testing.T) {
	cases := []struct {
		name    string
		storage bool
		wantErr bool
	}{
		{name: "none"},
		{name: "a storage that cannot be read", storage: true, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := amer.Options{WorkDir: t.TempDir(), Logger: slog.New(slog.DiscardHandler)}
			if c.storage {
				options.Archives = setupRefusingStorage(t)
			}
			var output bytes.Buffer

			err := listArchives(t.Context(), amer.New(options), &output)

			if c.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Empty(t, output.String())
		})
	}
}

func setupRefusingStorage(t *testing.T) amer.Archives {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	return amer.Archives{Endpoint: server.URL, Bucket: "archives", Key: archiveKey,
		AccessKey: s3AccessValue, SecretKey: s3SecretValue}
}
