package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

// front is the front of a project, with the digests of its files already hashed.
type front struct {
	files  fs.FS
	pages  *http.ServeMux
	origin string
	noHead sync.Once // the index without </head> is said once

	mu      sync.Mutex
	digests map[string]digest
}

// digest is that of a file, as long as its size and time are these.
type digest struct {
	size     int64
	modified time.Time
	sum      string
}

func newFront(files fs.FS, origin string) *front {
	return &front{files: files, origin: origin, digests: map[string]digest{}}
}

// serveFront serves the file of the path, else the page it is, else the index for the front's router.
func (s *server) serveFront(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	switch {
	case isHidden(name):
		s.notFound(w, r)
	case isFile(s.front.files, name):
		s.serveFrontFile(w, r, name)
	case s.servesPage(w, r):
	case path.Ext(name) == "" && isFile(s.front.files, indexFile):
		s.serveFrontFile(w, r, indexFile)
	default:
		s.notFound(w, r)
	}
}

// isHidden reports a path with an element beginning with a dot, which is never served.
func isHidden(name string) bool {
	return slices.ContainsFunc(strings.Split(name, "/"), func(element string) bool {
		return strings.HasPrefix(element, ".")
	})
}

func (s *server) serveFrontFile(w http.ResponseWriter, r *http.Request, name string) {
	content, sum, closeContent, err := s.front.open(name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer func() {
		if err := closeContent(); err != nil {
			s.logFailure(r, slog.LevelWarn, "close a file of the front", err)
		}
	}()
	w.Header().Set("Cache-Control", keptFor(name))
	w.Header().Set("ETag", `"`+sum+`"`)
	http.ServeContent(refusalWriter{w}, r, name, time.Time{}, content)
}

// open gives a file, ready to be read from its start, and its digest.
func (f *front) open(name string) (content io.ReadSeeker, sum string, closeContent func() error, err error) {
	file, err := f.files.Open(name)
	if err != nil {
		return nil, "", nil, err
	}
	content, sum, err = f.read(name, file)
	if err != nil {
		_ = file.Close()
		return nil, "", nil, err
	}
	return content, sum, file.Close, nil
}

func (f *front) read(name string, file fs.File) (io.ReadSeeker, string, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, "", err
	}
	content, seekable := file.(io.ReadSeeker)
	if !seekable {
		whole, err := io.ReadAll(file)
		if err != nil {
			return nil, "", err
		}
		content = bytes.NewReader(whole)
	}
	f.mu.Lock()
	known := f.digests[name]
	f.mu.Unlock()
	if known.sum != "" && known.size == info.Size() && known.modified.Equal(info.ModTime()) {
		return content, known.sum, nil
	}
	sum, err := digestOfContent(content)
	if err != nil {
		return nil, "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.digests[name] = digest{size: info.Size(), modified: info.ModTime(), sum: sum}
	return content, sum, nil
}

// digestOfContent hashes a content and brings it back to its start.
func digestOfContent(content io.ReadSeeker) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, content); err != nil {
		return "", err
	}
	_, err := content.Seek(0, io.SeekStart)
	return hex.EncodeToString(hash.Sum(nil)), err
}
