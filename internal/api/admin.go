package api

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

const (
	adminPrefix = "/_/"
	adminIndex  = "index.html"
	adminAssets = "assets/"

	// The admin loads its own files alone; its style sheet holds images as data.
	adminPolicy = "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; " +
		"form-action 'self'; frame-ancestors 'none'"
)

// HasAdmin reports whether the files hold a built admin.
func HasAdmin(files fs.FS) bool {
	return isFile(files, adminIndex)
}

func isFile(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)
	return err == nil && !info.IsDir()
}

func (s *server) serveAdmin(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, adminPrefix)
	if !isFile(s.admin, name) {
		if path.Ext(name) != "" {
			s.notFound(w, r)
			return
		}
		name = adminIndex
	}
	if !isFile(s.admin, name) {
		s.notFound(w, r)
		return
	}
	content, err := fs.ReadFile(s.admin, name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	cache := "no-cache"
	if strings.HasPrefix(name, adminAssets) {
		cache = "public, max-age=31536000, immutable"
	}
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("Content-Security-Policy", adminPolicy)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
}
