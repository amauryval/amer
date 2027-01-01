//go:build authdemo

package amer_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

type testFileShare struct {
	files sync.Map
}

func (s *testFileShare) serve(app *amer.App) amer.Function {
	return func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Cache-Control", "private, no-store")
		id, found := s.files.Load(r.PathValue("token"))
		if !found || id != r.PathValue("file") {
			return amer.ErrNotFound
		}
		return app.ServeSharedFile(w, r, id.(string))
	}
}

func sharedRequest(t *testing.T, client *http.Client, method, target string, header map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, target, nil)
	require.NoError(t, err)
	for key, value := range header {
		req.Header.Set(key, value)
	}
	return roundTrip(t, client, req)
}

func Test_App_ServeSharedFile_closed(t *testing.T) {
	app := amer.New(amer.Options{})
	writer := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/shared", nil)
	require.ErrorIs(t, app.ServeSharedFile(writer, request, "file"), amer.ErrClosed)
	assert.Equal(t, "private, no-store", writer.Header().Get("Cache-Control"))
}

func Test_App_ServeSharedFile(t *testing.T) {
	options := setupDemoOptions(t)
	setupChanges(t, options, schema.Change{Function: "shared", Access: schema.FunctionAccess{Public: true}})
	app, logs := setupApp(t, options)
	shares := &testFileShare{}
	app.FunctionAt("shared", "GET /share/{token}/{file}", shares.serve(app))
	base, _ := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)

	var img bytes.Buffer
	require.NoError(t, png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 512, 512))))
	content := img.String()
	status, body := call(t, admin, http.MethodPost, base+"/api/files?name=cover.png", "", content)
	require.Equal(t, http.StatusCreated, status)
	id := fileIDOf(t, body)
	status, body = call(t, admin, http.MethodPost, base+"/api/files?name=private.png&private=true", "", content)
	require.Equal(t, http.StatusCreated, status)
	privateID := fileIDOf(t, body)
	shares.files.Store("valid", id)
	shares.files.Store("private", privateID)
	address := base + "/share/valid/" + id

	require.Equal(t, http.StatusNotFound, statusOf(t, visitor, base+"/api/files/"+id))
	for _, c := range []struct {
		name, method, address string
		header                map[string]string
		status                int
		wantBody              string
	}{
		{name: "unknown share", method: http.MethodGet, address: base + "/share/unknown/" + id, status: http.StatusNotFound},
		{name: "different file", method: http.MethodGet, address: base + "/share/valid/" + privateID, status: http.StatusNotFound},
		{name: "private file", method: http.MethodGet, address: base + "/share/private/" + privateID, status: http.StatusNotFound},
		{name: "original", method: http.MethodGet, address: address, status: http.StatusOK, wantBody: content},
		{name: "head", method: http.MethodHead, address: address, status: http.StatusOK},
		{name: "range", method: http.MethodGet, address: address, header: map[string]string{"Range": "bytes=0-7"}, status: http.StatusPartialContent, wantBody: content[:8]},
	} {
		t.Run(c.name, func(t *testing.T) {
			resp, got := sharedRequest(t, visitor, c.method, c.address, c.header)
			assert.Equal(t, c.status, resp.StatusCode)
			if c.name == "unknown share" || c.name == "different file" {
				assert.Contains(t, resp.Header.Get("Cache-Control"), "no-store")
				return
			}
			assert.Equal(t, "private, no-store", resp.Header.Get("Cache-Control"))
			if c.status < 400 {
				assert.Equal(t, c.wantBody, got)
			}
		})
	}

	assert.Equal(t, http.StatusNotFound, statusOf(t, admin, base+"/share/private/"+privateID))

	resp, body := sharedRequest(t, visitor, http.MethodGet, address+"?width=256", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, body)
	assert.Equal(t, "private, no-store", resp.Header.Get("Cache-Control"))
	reduced, _, err := image.DecodeConfig(strings.NewReader(body))
	require.NoError(t, err)
	assert.Equal(t, 256, reduced.Width)

	resp, _ = sharedRequest(t, visitor, http.MethodGet, address, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	etag := resp.Header.Get("ETag")
	require.NotEmpty(t, etag)
	conditional := map[string]string{"If-None-Match": etag}
	resp, _ = sharedRequest(t, visitor, http.MethodGet, address, conditional)
	assert.Equal(t, http.StatusNotModified, resp.StatusCode)
	assert.Equal(t, "private, no-store", resp.Header.Get("Cache-Control"))
	shares.files.Delete("valid")
	resp, _ = sharedRequest(t, visitor, http.MethodGet, address, conditional)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Cache-Control"), "no-store")
}

func Test_App_ServeSharedFile_tiles(t *testing.T) {
	options := setupFileTilesOptions(t)
	options.BasePath = "/amer"
	setupChanges(t, options,
		schema.Change{Function: "shared-tiles", Access: schema.FunctionAccess{Public: true}},
		schema.Change{Function: "shared-tile", Access: schema.FunctionAccess{Public: true}},
	)
	app, logs := setupApp(t, options)
	shares := &testFileShare{}
	app.FunctionAt("shared-tiles", "GET /share/{token}/{file}/tiles/{column}", shares.serve(app))
	app.FunctionAt("shared-tile", "GET /share/{token}/{file}/tiles/{column}/{z}/{x}/{y}", shares.serve(app))
	base, _ := startApp(t, app, logs)
	admin := setupDemoAs(t, base+"/amer", "demo-admin")
	visitor := setupBrowser(t)
	id := sendPlaces(t, admin, base+"/amer", options.WorkDir)
	shares.files.Store("valid", id)
	address := base + "/share/valid/" + id

	resp, body := fetch(t, visitor, address+tileSetPath+"?fields=name", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, body)
	assert.Equal(t, "private, no-store", resp.Header.Get("Cache-Control"))
	var set struct{ Tiles []string }
	require.NoError(t, json.Unmarshal([]byte(body), &set))
	require.Equal(t, []string{address + tileSetPath + "/{z}/{x}/{y}?fields=name"}, set.Tiles)

	tile := address + tilePath + "?fields=name"
	resp, body = fetch(t, visitor, tile, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, body)
	assert.Equal(t, "private, no-store", resp.Header.Get("Cache-Control"))
	require.NotEmpty(t, resp.Header.Get("ETag"))
	shares.files.Delete("valid")
	resp, _ = fetch(t, visitor, tile, map[string]string{"If-None-Match": resp.Header.Get("ETag")})
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Cache-Control"), "no-store")
}
