package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var modified = time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)

func listing(truncated bool, token string, keys ...string) string {
	var b strings.Builder
	b.WriteString("<ListBucketResult>")
	for _, key := range keys {
		fmt.Fprintf(&b, "<Contents><Key>%s</Key><Size>3</Size><LastModified>2013-05-24T00:00:00.000Z</LastModified></Contents>", key)
	}
	fmt.Fprintf(&b, "<IsTruncated>%t</IsTruncated><NextContinuationToken>%s</NextContinuationToken></ListBucketResult>", truncated, token)
	return b.String()
}

func Test_Bucket_Get(t *testing.T) {
	cases := []struct {
		name         string
		answer       answerFunc
		wantContent  string
		wantErr      bool
		wantNotExist bool
	}{
		{name: "content", answer: override(http.MethodGet, "", http.StatusOK, "hello"), wantContent: "hello"},
		{name: "absent key", answer: override(http.MethodGet, "", http.StatusNotFound, noSuchKey), wantErr: true, wantNotExist: true},
		{name: "absent bucket", answer: override(http.MethodGet, "", http.StatusNotFound, noSuchBucket), wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, _ := setupBucket(t, c.answer)
			content, err := b.Get(context.Background(), "a")
			if c.wantErr {
				require.Error(t, err)
				assert.Equal(t, c.wantNotExist, errors.Is(err, fs.ErrNotExist))
				return
			}
			require.NoError(t, err)
			defer func() { _ = content.Close() }()
			body, err := io.ReadAll(content)
			require.NoError(t, err)
			assert.Equal(t, c.wantContent, string(body))
		})
	}
}

func Test_Bucket_Remove(t *testing.T) {
	cases := []struct {
		name    string
		answer  answerFunc
		wantErr bool
	}{
		{name: "removed", answer: serveStorage},
		{name: "absent key is no failure", answer: override(http.MethodDelete, "", http.StatusNotFound, noSuchKey)},
		{name: "absent bucket is a failure", answer: override(http.MethodDelete, "", http.StatusNotFound, noSuchBucket), wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, _ := setupBucket(t, c.answer)
			err := b.Remove(context.Background(), "a")
			if c.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func Test_Bucket_List(t *testing.T) {
	cases := []struct {
		name        string
		pages       []string
		wantObjects []Object
		wantQueries []string
		wantErr     bool
	}{
		{
			name:        "one page",
			pages:       []string{listing(false, "", "p/a")},
			wantObjects: []Object{{Name: "a", Size: 3, Modified: modified}},
			wantQueries: []string{"list-type=2&prefix=p%2F"},
		},
		{
			name:  "follows the continuation token",
			pages: []string{listing(true, "t1", "p/a"), listing(false, "", "p/b")},
			wantObjects: []Object{
				{Name: "a", Size: 3, Modified: modified},
				{Name: "b", Size: 3, Modified: modified},
			},
			wantQueries: []string{"list-type=2&prefix=p%2F", "continuation-token=t1&list-type=2&prefix=p%2F"},
		},
		{
			name:        "truncated without a token",
			pages:       []string{listing(true, "", "p/a")},
			wantQueries: []string{"list-type=2&prefix=p%2F"},
			wantErr:     true,
		},
		{
			name:        "truncated with a repeated token",
			pages:       []string{listing(true, "t1", "p/a"), listing(true, "t1", "p/b")},
			wantQueries: []string{"list-type=2&prefix=p%2F", "continuation-token=t1&list-type=2&prefix=p%2F"},
			wantErr:     true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, func(w http.ResponseWriter, r *http.Request, n int) {
				_, _ = fmt.Fprint(w, c.pages[n])
			})
			objects, err := b.List(context.Background())
			var queries []string
			for _, e := range f.exchanges() {
				queries = append(queries, e.query)
			}
			assert.Equal(t, c.wantQueries, queries)
			if c.wantErr {
				assert.ErrorContains(t, err, "continuation token")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantObjects, objects)
		})
	}
}

func Test_Bucket_EmptyName(t *testing.T) {
	cases := []struct {
		name string
		call func(b *Bucket) error
	}{
		{name: "put", call: func(b *Bucket) error {
			return b.Put(context.Background(), "", strings.NewReader("x"))
		}},
		{name: "get", call: func(b *Bucket) error {
			_, err := b.Get(context.Background(), "")
			return err
		}},
		{name: "remove", call: func(b *Bucket) error {
			return b.Remove(context.Background(), "")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, serveStorage)
			assert.ErrorContains(t, c.call(b), "empty name")
			assert.Empty(t, f.exchanges())
		})
	}
}

func Test_Bucket_Addresses(t *testing.T) {
	cases := []struct {
		name      string
		call      func(b *Bucket) error
		wantQuery string
	}{
		{
			name: "object name escaped",
			call: func(b *Bucket) error {
				return b.Remove(context.Background(), "a b")
			},
		},
		{
			name: "upload identifier escaped",
			call: func(b *Bucket) error {
				return b.abortUpload(context.Background(), "p/a b", "u/1+")
			},
			wantQuery: "uploadId=u%2F1%2B",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, serveStorage)
			require.NoError(t, c.call(b))
			exchanges := f.exchanges()
			require.Len(t, exchanges, 1)
			assert.Equal(t, "/bk/p/a%20b", exchanges[0].path)
			assert.Equal(t, c.wantQuery, exchanges[0].query)
		})
	}
}
