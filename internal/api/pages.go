package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/store"
)

// Page is what the head of a page of the front says; an empty field leaves the index's own.
type Page struct {
	Title, Description string
	// Image is an address; one starting with / is of this instance.
	Image string
}

// PageFunc gives the head of the page a request asks, ErrNotFound when there is no such page.
type PageFunc func(*http.Request) (Page, error)

// servesPage answers the request when its path is that of a page, and reports whether it did.
func (s *server) servesPage(w http.ResponseWriter, r *http.Request) bool {
	if !s.front.isPage(r) {
		return false
	}
	s.front.pages.ServeHTTP(w, r)
	return true
}

// isPage reports a path whose head the project gives.
func (f *front) isPage(r *http.Request) bool {
	_, pattern := f.pages.Handler(r)
	return pattern != ""
}

// routePages routes the pages of the front, their paths being already checked against one another.
func (s *server) routePages(pages map[string]PageFunc, privatePages map[string]bool) {
	s.front.pages = http.NewServeMux()
	for pattern, head := range pages {
		s.front.pages.HandleFunc(http.MethodGet+" "+pattern, func(w http.ResponseWriter, r *http.Request) {
			s.servePage(w, r, head, privatePages[pattern])
		})
	}
}

func (s *server) servePage(w http.ResponseWriter, r *http.Request, head PageFunc, private bool) {
	if private {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	}
	index, err := fs.ReadFile(s.front.files, indexFile)
	if errors.Is(err, fs.ErrNotExist) {
		err = store.ErrNotFound
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page, err := callPage(r, head)
	switch {
	case errors.Is(err, store.ErrNotFound):
		s.answerPage(w, r, http.StatusNotFound, index, private)
		return
	case err != nil:
		s.logFailure(r, slog.LevelError, "the head of a page failed", err)
	default:
		index = s.withHead(r, index, page)
	}
	s.answerPage(w, r, http.StatusOK, index, private)
}

func callPage(r *http.Request, head PageFunc) (page Page, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v\n%s", p, debug.Stack())
		}
	}()
	return head(r)
}

func (s *server) withHead(r *http.Request, index []byte, page Page) []byte {
	if strings.HasPrefix(page.Image, "/") && !strings.HasPrefix(page.Image, "//") {
		page.Image = originOf(s.front.origin, r) + page.Image
	}
	written, ok := writeHead(index, page)
	if !ok {
		s.front.noHead.Do(func() {
			s.logger.Warn("The index.html of the front has no </head>: its pages are served without their head")
		})
	}
	return written
}

// originOf is the public address of the instance, or else that of the request.
func originOf(public string, r *http.Request) string {
	if public != "" {
		return public
	}
	if r.TLS != nil {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

func (s *server) answerPage(w http.ResponseWriter, r *http.Request, status int, content []byte, private bool) {
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	if !private {
		header.Set("Cache-Control", keptChecked)
	}
	if status == http.StatusOK && !private {
		sum := sha256.Sum256(content)
		header.Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
		http.ServeContent(refusalWriter{w}, r, indexFile, time.Time{}, bytes.NewReader(content))
		return
	}
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := w.Write(content); err != nil {
		s.logFailure(r, slog.LevelDebug, "write a page", err)
	}
}
