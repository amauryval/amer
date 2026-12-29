package s3

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func cutConnection(w http.ResponseWriter, r *http.Request, _ int) {
	w.Header().Set("Content-Length", "100")
	w.WriteHeader(http.StatusOK)
	w.(http.Flusher).Flush()
	conn, _, err := w.(http.Hijacker).Hijack()
	if err == nil {
		_ = conn.Close()
	}
}

func stalledBody(w http.ResponseWriter, r *http.Request, _ int) {
	w.Header().Set("Content-Length", "100")
	w.WriteHeader(http.StatusOK)
	w.(http.Flusher).Flush()
	<-r.Context().Done()
}

func Test_Bucket_List_Retries(t *testing.T) {
	cases := []struct {
		name         string
		answer       answerFunc
		wantAttempts int
	}{
		{name: "server error", answer: override(http.MethodGet, "", http.StatusInternalServerError, ""), wantAttempts: 4},
		{name: "too many requests", answer: override(http.MethodGet, "", http.StatusTooManyRequests, ""), wantAttempts: 4},
		{name: "slow down", answer: override(http.MethodGet, "", http.StatusServiceUnavailable, `<Error><Code>SlowDown</Code></Error>`), wantAttempts: 4},
		{name: "cut connection", answer: cutConnection, wantAttempts: 4},
		{name: "bad request is final", answer: override(http.MethodGet, "", http.StatusBadRequest, ""), wantAttempts: 1},
		{name: "forbidden is final", answer: override(http.MethodGet, "", http.StatusForbidden, ""), wantAttempts: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, f := setupBucket(t, c.answer)
			_, err := b.List(context.Background())
			require.Error(t, err)
			assert.Equal(t, c.wantAttempts, f.count(http.MethodGet, ""))
		})
	}
}

func Test_Bucket_Get_CancelDuringPause(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b, _ := setupBucket(t, override(http.MethodGet, "", http.StatusInternalServerError, ""))
	b.pause = time.Hour
	time.AfterFunc(20*time.Millisecond, cancel)
	start := time.Now()
	_, err := b.Get(ctx, "a")
	assert.ErrorIs(t, err, context.Canceled)
	assert.Less(t, time.Since(start), time.Minute)
}

func Test_Bucket_List_Stall(t *testing.T) {
	b, _ := setupBucket(t, stalledBody)
	b.client = newClient(50 * time.Millisecond)
	_, err := b.List(context.Background())
	assert.ErrorContains(t, err, "s3: list")
}

func Test_Bucket_Get_Redirect(t *testing.T) {
	b, f := setupBucket(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(http.StatusFound)
	})
	_, err := b.Get(context.Background(), "a")
	assert.ErrorContains(t, err, "status 302")
	assert.Len(t, f.exchanges(), 1)
}
