package s3

import (
	"context"
	"net"
	"net/http"
	"time"
)

const (
	connectBound = 10 * time.Second
	headerBound  = time.Minute
	keptBound    = 30 * time.Second
	writeSlice   = 64 << 10
)

// newClient bounds every wait but not the length of a transfer, and follows no redirect.
func newClient(idle time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: connectBound}
	return &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				conn, err := dialer.DialContext(ctx, network, address)
				if err != nil {
					return nil, err
				}
				return &idleConn{Conn: conn, idle: idle}, nil
			},
			TLSHandshakeTimeout:   connectBound,
			ResponseHeaderTimeout: headerBound,
			IdleConnTimeout:       keptBound,
			DisableCompression:    true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// idleConn fails a read or a write that moves nothing for the idle time.
type idleConn struct {
	net.Conn
	idle time.Duration
}

// Read waits for bytes no longer than the idle time.
func (c *idleConn) Read(p []byte) (int, error) {
	if err := c.extend(); err != nil {
		return 0, err
	}
	return c.Conn.Read(p)
}

// Write sends by slices, so that the bound is on progress and not on the whole of a part.
func (c *idleConn) Write(p []byte) (int, error) {
	written := 0
	for written < len(p) {
		if err := c.extend(); err != nil {
			return written, err
		}
		n, err := c.Conn.Write(p[written:min(written+writeSlice, len(p))])
		written += n
		if err != nil {
			return written, err
		}
	}
	return written, nil
}

// extend pushes both deadlines: the read awaiting an answer lives on while the request is written.
func (c *idleConn) extend() error {
	return c.SetDeadline(time.Now().Add(c.idle))
}
