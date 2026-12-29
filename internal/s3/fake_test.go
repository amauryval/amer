package s3

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	testAccess   = "AKIAIOSFODNN7EXAMPLE"
	testSecret   = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	noSuchKey    = `<Error><Code>NoSuchKey</Code><Message>no such key</Message></Error>`
	noSuchBucket = `<Error><Code>NoSuchBucket</Code><Message>no such bucket</Message></Error>`
)

type answerFunc func(w http.ResponseWriter, r *http.Request, n int)

type exchange struct {
	method, path, query string
	body                []byte
}

type fake struct {
	mu   sync.Mutex
	seen []exchange
}

func (f *fake) exchanges() []exchange {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.seen)
}

func (f *fake) count(method, query string) int {
	n := 0
	for _, e := range f.exchanges() {
		if e.method == method && strings.Contains(e.query, query) {
			n++
		}
	}
	return n
}

func setupBucket(t *testing.T, answer answerFunc) (*Bucket, *fake) {
	t.Helper()
	f := &fake{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		n := len(f.seen)
		f.seen = append(f.seen, exchange{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery, body: body})
		f.mu.Unlock()
		answer(w, r, n)
	}))
	t.Cleanup(server.Close)
	b, err := New(Settings{Endpoint: server.URL, Bucket: "bk", Prefix: "p", AccessKey: testAccess, SecretKey: testSecret})
	require.NoError(t, err)
	b.pause = time.Millisecond
	b.partSize = 4
	return b, f
}

func serveStorage(w http.ResponseWriter, r *http.Request, _ int) {
	query := r.URL.Query()
	switch {
	case r.Method == http.MethodPost && query.Has("uploads"):
		_, _ = fmt.Fprint(w, "<InitiateMultipartUploadResult><UploadId>u1</UploadId></InitiateMultipartUploadResult>")
	case r.Method == http.MethodPut && query.Has("partNumber"):
		w.Header().Set("ETag", "e"+query.Get("partNumber"))
	case r.Method == http.MethodPost && query.Has("uploadId"):
		_, _ = fmt.Fprint(w, "<CompleteMultipartUploadResult></CompleteMultipartUploadResult>")
	case r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	}
}

func override(method, query string, status int, body string) answerFunc {
	return func(w http.ResponseWriter, r *http.Request, n int) {
		if r.Method != method || !strings.Contains(r.URL.RawQuery, query) {
			serveStorage(w, r, n)
			return
		}
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}
}
