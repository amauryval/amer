// Package outgoing makes the HTTP client of the calls to other servers: public addresses only,
// one deadline and a maximum size of the answer.
package outgoing

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

const (
	defaultTimeout  = 30 * time.Second
	defaultMaxBytes = 10 << 20

	maxHeaderBytes      = 64 << 10
	tlsHandshakeTimeout = 10 * time.Second
	idleTimeout         = 90 * time.Second
	maxIdleConnections  = 100
)

// ErrAddressRefused is the failure of a call to an address that is not a public one.
var ErrAddressRefused = errors.New("outgoing: address refused, not a public one")

// NewClient returns a client with one deadline per call and a maximum size of the answer.
// A value of zero or less takes the default.
func NewClient(timeout time.Duration, maxBytes int64) *http.Client {
	return newClient(timeout, maxBytes, isPublic)
}

func newClient(timeout time.Duration, maxBytes int64, allowed func(netip.Addr) bool) *http.Client {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if maxBytes <= 0 {
		maxBytes = defaultMaxBytes
	}
	dialer := &net.Dialer{Control: control(allowed)}
	transport := &http.Transport{
		DialContext:            dialer.DialContext,
		ForceAttemptHTTP2:      true,
		MaxResponseHeaderBytes: maxHeaderBytes,
		TLSHandshakeTimeout:    tlsHandshakeTimeout,
		IdleConnTimeout:        idleTimeout,
		MaxIdleConns:           maxIdleConnections,
		ExpectContinueTimeout:  time.Second,
	}
	return &http.Client{Timeout: timeout, Transport: &capped{next: transport, maxBytes: maxBytes}}
}

// control runs on each connection, once the name is resolved and before anything is sent.
func control(allowed func(netip.Addr) bool) func(string, string, syscall.RawConn) error {
	return func(network, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil || network != "tcp4" && network != "tcp6" || !allowed(target.Addr()) {
			return fmt.Errorf("%w: %s %s", ErrAddressRefused, network, address)
		}
		return nil
	}
}
