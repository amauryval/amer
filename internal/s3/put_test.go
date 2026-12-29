package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func requireAborted(t *testing.T, f *fake) {
	t.Helper()
	exchanges := f.exchanges()
	require.NotEmpty(t, exchanges)
	last := exchanges[len(exchanges)-1]
	assert.Equal(t, http.MethodDelete, last.method)
	assert.Equal(t, "uploadId=u1", last.query)
}

func Test_Bucket_Put_Single(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{name: "empty content", content: ""},
		{name: "exactly one part", content: "abcd"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, serveStorage)
			require.NoError(t, b.Put(context.Background(), "name", strings.NewReader(c.content)))
			exchanges := f.exchanges()
			require.Len(t, exchanges, 1)
			assert.Equal(t, http.MethodPut, exchanges[0].method)
			assert.Empty(t, exchanges[0].query)
			assert.Equal(t, c.content, string(exchanges[0].body))
		})
	}
}

func Test_Bucket_Put_Parts(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantParts []string
	}{
		{name: "two parts", content: "abcdefgh", wantParts: []string{"abcd", "efgh"}},
		{name: "a third part of one byte", content: "abcdefghi", wantParts: []string{"abcd", "efgh", "i"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, serveStorage)
			require.NoError(t, b.Put(context.Background(), "name", strings.NewReader(c.content)))
			exchanges := f.exchanges()
			require.Len(t, exchanges, len(c.wantParts)+2)
			assert.Equal(t, http.MethodPost, exchanges[0].method)
			assert.Equal(t, "uploads=", exchanges[0].query)
			var wantCompleted []completedPart
			for i, part := range c.wantParts {
				sent := exchanges[i+1]
				assert.Equal(t, http.MethodPut, sent.method)
				assert.Equal(t, fmt.Sprintf("partNumber=%d&uploadId=u1", i+1), sent.query)
				assert.Equal(t, part, string(sent.body))
				wantCompleted = append(wantCompleted, completedPart{PartNumber: i + 1, ETag: fmt.Sprintf("e%d", i+1)})
			}
			last := exchanges[len(exchanges)-1]
			assert.Equal(t, http.MethodPost, last.method)
			assert.Equal(t, "uploadId=u1", last.query)
			var completed struct {
				Parts []completedPart `xml:"Part"`
			}
			require.NoError(t, xml.Unmarshal(last.body, &completed))
			assert.Equal(t, wantCompleted, completed.Parts)
		})
	}
}

func Test_Bucket_Put_Aborts(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name     string
		content  io.Reader
		answer   answerFunc
		maxParts int
		wantErr  string
	}{
		{
			name:    "failed part",
			content: strings.NewReader("abcdefghi"),
			answer:  override(http.MethodPut, "partNumber=2", http.StatusBadRequest, ""),
			wantErr: "s3: send part: status 400",
		},
		{
			name:    "source failure",
			content: io.MultiReader(strings.NewReader("abcdefghi"), iotest.ErrReader(boom)),
			answer:  serveStorage,
			wantErr: "boom",
		},
		{
			name:     "too many parts",
			content:  strings.NewReader("abcdefghi"),
			answer:   serveStorage,
			maxParts: 2,
			wantErr:  "s3: put: content longer than 2 parts of 4 bytes",
		},
		{
			name:    "failed completion",
			content: strings.NewReader("abcdefghi"),
			answer:  override(http.MethodPost, "uploadId", http.StatusBadRequest, ""),
			wantErr: "s3: complete upload: status 400",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, c.answer)
			if c.maxParts > 0 {
				b.maxParts = c.maxParts
			}
			err := b.Put(context.Background(), "name", c.content)
			assert.ErrorContains(t, err, c.wantErr)
			requireAborted(t, f)
		})
	}
}

func Test_Bucket_Put_CancelAborts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b, f := setupBucket(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if r.URL.Query().Get("partNumber") == "2" {
			cancel()
		}
		serveStorage(w, r, n)
	})
	err := b.Put(ctx, "name", strings.NewReader("abcdefgh"))
	require.Error(t, err)
	requireAborted(t, f)
}

func Test_Bucket_Put_CompletionError(t *testing.T) {
	cases := []struct {
		name         string
		body         string
		wantAttempts int
		wantErr      string
	}{
		{
			name:         "access denied is final",
			body:         `<Error><Code>AccessDenied</Code><Message>denied</Message></Error>`,
			wantAttempts: 1,
			wantErr:      "s3: complete upload: status 200 AccessDenied: denied",
		},
		{
			name:         "internal error is tried again",
			body:         `<Error><Code>InternalError</Code><Message>try again</Message></Error>`,
			wantAttempts: 4,
			wantErr:      "s3: complete upload: status 200 InternalError: try again",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, override(http.MethodPost, "uploadId", http.StatusOK, c.body))
			err := b.Put(context.Background(), "name", strings.NewReader("abcdefgh"))
			require.EqualError(t, err, c.wantErr)
			assert.Equal(t, c.wantAttempts, f.count(http.MethodPost, "uploadId"))
			requireAborted(t, f)
		})
	}
}
