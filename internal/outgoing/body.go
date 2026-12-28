package outgoing

import (
	"errors"
	"io"
	"net/http"
)

// ErrTooLarge is the failure of reading an answer past its maximum size.
var ErrTooLarge = errors.New("outgoing: answer too large")

type capped struct {
	next     http.RoundTripper
	maxBytes int64
}

// RoundTrip drops the caller's Accept-Encoding: the transport then decompresses by itself, and the
// bytes counted are the decompressed ones.
func (c *capped) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.Header.Get("Accept-Encoding") != "" {
		request = request.Clone(request.Context())
		request.Header.Del("Accept-Encoding")
	}
	response, err := c.next.RoundTrip(request)
	if err != nil {
		return nil, err
	}
	response.Body = &cappedBody{ReadCloser: response.Body, left: c.maxBytes}
	return response, nil
}

type cappedBody struct {
	io.ReadCloser
	left int64
}

// Read asks for one byte more than what is left, to tell an answer of the maximum from a longer one.
func (b *cappedBody) Read(p []byte) (int, error) {
	if b.left < 0 {
		return 0, ErrTooLarge
	}
	if int64(len(p))-1 > b.left {
		p = p[:b.left+1]
	}
	n, err := b.ReadCloser.Read(p)
	b.left -= int64(n)
	if b.left < 0 {
		return n - 1, ErrTooLarge
	}
	return n, err
}
