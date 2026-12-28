package api

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	widthValues   = `{"path":"width","code":"values","params":{"values":[256,512,1024]}}`
	widthAccept   = `{"path":"width","code":"accept","params":{"accept":["image/jpeg","image/png","image/webp"]}}`
	widthDouble   = `{"path":"width","code":"duplicate"}`
	linkRefusal   = `{"path":"url","code":"read_only"}`
	immutableKept = "public, max-age=31536000, immutable"
	askAgainKept  = "private, no-cache"
)

func pictureOf(width, height int, alpha uint8) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 40, B: 90, A: alpha})
		}
	}
	return img
}

func jpegBody(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

func pngBody(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func foundImage(public bool, mediaType, name string, body []byte) store.FoundFile {
	found := foundFile(public, mediaType, name)
	found.Record[schema.FileDigest] = digestOf(string(body))
	return found
}

func Test_server_fileContent_widthRefused(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		found    store.FoundFile
		wantBody string
	}{
		{name: "a width not offered", target: contentTarget + "?width=300", wantBody: problemsBody(widthValues)},
		{name: "a width not a number", target: contentTarget + "?width=abc", wantBody: problemsBody(widthValues)},
		{name: "a width with a leading zero", target: contentTarget + "?width=0256", wantBody: problemsBody(widthValues)},
		{name: "an empty width", target: contentTarget + "?width=", wantBody: problemsBody(widthValues)},
		{name: "a width given twice", target: contentTarget + "?width=512&width=512", wantBody: problemsBody(widthDouble)},
		{name: "a pdf", target: contentTarget + "?width=512", found: foundFile(true, "application/pdf", "a.pdf"),
			wantBody: problemsBody(widthAccept)},
		{name: "a link", target: contentTarget + "?width=512", found: store.FoundFile{Link: true},
			wantBody: problemsBody(linkRefusal)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _, _ := setupFileAPI(t, Config{Files: &fakeFiles{found: c.found}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileContent_width(t *testing.T) {
	cases := []struct {
		name       string
		mediaType  string
		fileName   string
		body       []byte
		wantType   string
		wantName   string
		wantWidth  int
		wantSuffix string
	}{
		{name: "a jpeg wider than the width", mediaType: "image/jpeg", fileName: "a.jpg", body: jpegBody(t, pictureOf(1200, 900, 255)),
			wantType: "image/jpeg", wantName: "a.jpg", wantWidth: 512, wantSuffix: "-512"},
		{name: "a jpeg kept under its name", mediaType: "image/jpeg", fileName: "a.jpeg", body: jpegBody(t, pictureOf(1200, 900, 255)),
			wantType: "image/jpeg", wantName: "a.jpeg", wantWidth: 512, wantSuffix: "-512"},
		{name: "an opaque png", mediaType: "image/png", fileName: "a.png", body: pngBody(t, pictureOf(1200, 900, 255)),
			wantType: "image/jpeg", wantName: "a.jpg", wantWidth: 512, wantSuffix: "-512"},
		{name: "a transparent png", mediaType: "image/png", fileName: "a.png", body: pngBody(t, pictureOf(1200, 900, 0)),
			wantType: "image/png", wantName: "a.png", wantWidth: 512, wantSuffix: "-512"},
		{name: "a webp reduced to a jpeg", mediaType: "image/webp", fileName: "a.webp", body: jpegBody(t, pictureOf(1200, 900, 255)),
			wantType: "image/jpeg", wantName: "a.jpg", wantWidth: 512, wantSuffix: "-512"},
		{name: "a jpeg narrower than the width", mediaType: "image/jpeg", fileName: "a.jpg", body: jpegBody(t, pictureOf(400, 300, 255)),
			wantType: "image/jpeg", wantName: "a.jpg", wantWidth: 400},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{found: foundImage(true, c.mediaType, c.fileName, c.body)}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})
			keepBody(t, dir, c.body)

			rec := serve(handler, setupRequest(t, http.MethodGet, contentTarget+"?width=512", "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantType, rec.Header().Get("Content-Type"))
			assert.Equal(t, "inline; filename="+c.wantName, rec.Header().Get("Content-Disposition"))
			assert.Equal(t, `"`+digestOf(string(c.body))+c.wantSuffix+`"`, rec.Header().Get("ETag"))
			assert.Equal(t, sandboxed, rec.Header().Get("Content-Security-Policy"))
			config, _, err := image.DecodeConfig(rec.Body)
			require.NoError(t, err)
			assert.Equal(t, c.wantWidth, config.Width)
		})
	}
}

func Test_server_fileContent_widthCache(t *testing.T) {
	body := jpegBody(t, pictureOf(1200, 900, 255))
	digest := digestOf(string(body))
	cases := []struct {
		name       string
		withDigest bool
		public     bool
		wantCache  string
	}{
		{name: "the digest of a public file", withDigest: true, public: true, wantCache: immutableKept},
		{name: "no digest", public: true, wantCache: askAgainKept},
		{name: "the digest of a file not public", withDigest: true, wantCache: askAgainKept},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{found: foundImage(c.public, "image/jpeg", "a.jpg", body)}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})
			keepBody(t, dir, body)
			target := contentTarget + "?width=512"
			if c.withDigest {
				target += "&v=" + digest
			}

			rec := serve(handler, setupRequest(t, http.MethodGet, target, "", nil))

			assert.Equal(t, c.wantCache, rec.Header().Get("Cache-Control"))
		})
	}
}

func Test_server_fileContent_widthStatus(t *testing.T) {
	body := jpegBody(t, pictureOf(1200, 900, 255))
	etag := `"` + digestOf(string(body)) + `-512"`
	cases := []struct {
		name       string
		headers    map[string]string
		wantStatus int
	}{
		{name: "the reduced image whole", wantStatus: http.StatusOK},
		{name: "a range of the reduced image", headers: map[string]string{"Range": "bytes=0-4"}, wantStatus: http.StatusPartialContent},
		{name: "the reduced image already held", headers: map[string]string{"If-None-Match": etag}, wantStatus: http.StatusNotModified},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeFiles{found: foundImage(true, "image/jpeg", "a.jpg", body)}
			handler, dir, _ := setupFileAPI(t, Config{Files: fake})
			keepBody(t, dir, body)

			rec := serve(handler, setupRequest(t, http.MethodGet, contentTarget+"?width=512", "", c.headers))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}

func Test_server_fileContent_widthGone(t *testing.T) {
	body := jpegBody(t, pictureOf(1200, 900, 255))
	fake := &fakeFiles{found: foundImage(true, "image/jpeg", "a.jpg", body)}
	handler, _, logs := setupFileAPI(t, Config{Files: fake})

	rec := serve(handler, setupRequest(t, http.MethodGet, contentTarget+"?width=512", "", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"code":"not_found"}`, rec.Body.String())
	assert.Contains(t, logs.String(), "file=a content="+contentID)
}
