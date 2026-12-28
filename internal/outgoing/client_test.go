package outgoing

import (
	"bytes"
	"compress/gzip"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const limit = 1 << 10

func Test_NewClient_refusesPrivateAddress(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "localhost"} {
		t.Run(host, func(t *testing.T) {
			var hits atomic.Int32
			server := setupServer(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				hits.Add(1)
			}))
			client := NewClient(0, 0)
			request := setupRequest(t, strings.Replace(server.URL, "127.0.0.1", host, 1), "")

			_, err := client.Do(request)

			require.ErrorIs(t, err, ErrAddressRefused)
			assert.Zero(t, hits.Load())
		})
	}
}

func Test_NewClient_refusesRedirect(t *testing.T) {
	var hits atomic.Int32
	server := setupServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, "http://10.0.0.1/", http.StatusFound)
	}))
	client := newClient(time.Second, limit, func(address netip.Addr) bool {
		return address == netip.MustParseAddr("127.0.0.1")
	})
	request := setupRequest(t, server.URL, "")

	_, err := client.Do(request)

	require.ErrorIs(t, err, ErrAddressRefused)
	assert.Equal(t, int32(1), hits.Load())
}

func Test_NewClient_defaults(t *testing.T) {
	cases := []struct {
		name     string
		timeout  time.Duration
		maxBytes int64
	}{
		{name: "zero"},
		{name: "negative", timeout: -time.Second, maxBytes: -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := NewClient(c.timeout, c.maxBytes)

			assert.Equal(t, 30*time.Second, client.Timeout)
			wrapper, ok := client.Transport.(*capped)
			require.True(t, ok)
			assert.Equal(t, int64(10<<20), wrapper.maxBytes)
			base, ok := wrapper.next.(*http.Transport)
			require.True(t, ok)
			assert.Nil(t, base.Proxy)
		})
	}
}

func Test_capped_RoundTrip(t *testing.T) {
	cases := []struct {
		name     string
		size     int
		chunked  bool
		wantErr  error
		wantNext error
	}{
		{name: "exact maximum with Content-Length", size: limit, wantNext: io.EOF},
		{name: "exact maximum chunked", size: limit, chunked: true, wantNext: io.EOF},
		{name: "one byte over with Content-Length", size: limit + 1, wantErr: ErrTooLarge, wantNext: ErrTooLarge},
		{name: "one byte over chunked", size: limit + 1, chunked: true, wantErr: ErrTooLarge, wantNext: ErrTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server := setupServer(t, answerWith(bytes.Repeat([]byte("a"), c.size), "", c.chunked))
			client := setupClient(time.Second, limit)
			request := setupRequest(t, server.URL, "")

			response, err := client.Do(request)
			require.NoError(t, err)
			defer func() { _ = response.Body.Close() }()

			got, err := io.ReadAll(response.Body)
			assert.Equal(t, strings.Repeat("a", limit), string(got))
			assert.ErrorIs(t, err, c.wantErr)
			_, err = response.Body.Read(make([]byte, 1))
			assert.ErrorIs(t, err, c.wantNext)
		})
	}
}

func Test_capped_RoundTrip_gzip(t *testing.T) {
	cases := []struct {
		name           string
		size           int
		acceptEncoding string
		wantErr        error
	}{
		{name: "within the maximum", size: limit},
		{name: "within the maximum with Accept-Encoding", size: limit, acceptEncoding: "gzip"},
		{name: "over the maximum", size: limit + 1, wantErr: ErrTooLarge},
		{name: "over the maximum with Accept-Encoding", size: limit + 1, acceptEncoding: "gzip", wantErr: ErrTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := setupGzip(t, bytes.Repeat([]byte("a"), c.size))
			server := setupServer(t, answerWith(body, "gzip", false))
			client := setupClient(time.Second, limit)
			request := setupRequest(t, server.URL, c.acceptEncoding)

			response, err := client.Do(request)
			require.NoError(t, err)
			defer func() { _ = response.Body.Close() }()

			got, err := io.ReadAll(response.Body)
			assert.Equal(t, strings.Repeat("a", limit), string(got))
			assert.ErrorIs(t, err, c.wantErr)
			assert.Equal(t, c.acceptEncoding, request.Header.Get("Accept-Encoding"))
		})
	}
}

func Test_newClient_timeoutAwaitingAnswer(t *testing.T) {
	server := setupServer(t, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	client := setupClient(100*time.Millisecond, limit)
	request := setupRequest(t, server.URL, "")
	start := time.Now()

	_, err := client.Do(request)

	var netErr net.Error
	require.ErrorAs(t, err, &netErr)
	assert.True(t, netErr.Timeout())
	assert.Less(t, time.Since(start), 5*time.Second)
}

func Test_newClient_timeoutReadingAnswer(t *testing.T) {
	server := setupServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = http.NewResponseController(w).Flush()
		<-r.Context().Done()
	}))
	client := setupClient(100*time.Millisecond, limit)
	request := setupRequest(t, server.URL, "")

	response, err := client.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	_, err = io.ReadAll(response.Body)

	var netErr net.Error
	require.ErrorAs(t, err, &netErr)
	assert.True(t, netErr.Timeout())
}

func setupServer(t *testing.T, handler http.Handler) *httptest.Server {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func setupClient(timeout time.Duration, maxBytes int64) *http.Client {
	return newClient(timeout, maxBytes, func(netip.Addr) bool { return true })
}

func setupRequest(t *testing.T, url, acceptEncoding string) *http.Request {
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	require.NoError(t, err)
	if acceptEncoding != "" {
		request.Header.Set("Accept-Encoding", acceptEncoding)
	}
	return request
}

func setupGzip(t *testing.T, body []byte) []byte {
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	_, err := writer.Write(body)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func answerWith(body []byte, contentEncoding string, chunked bool) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if contentEncoding != "" {
			w.Header().Set("Content-Encoding", contentEncoding)
		}
		if !chunked {
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		}
		_, _ = w.Write(body)
		if chunked {
			_ = http.NewResponseController(w).Flush()
		}
	}
}
