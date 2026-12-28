package amer

import (
	"net/http"
	"time"

	"github.com/amauryval/amer/internal/outgoing"
)

// The failures of a call made with a client of NewClient, found by errors.Is.
var (
	// ErrAddressRefused is the failure of a call to an address that is not a public one.
	ErrAddressRefused = outgoing.ErrAddressRefused
	// ErrTooLarge is the failure of reading an answer past its maximum size.
	ErrTooLarge = outgoing.ErrTooLarge
)

// CallOptions bounds a call to another server. Zero values are 30 s and 10 MiB.
type CallOptions struct {
	Timeout  time.Duration
	MaxBytes int64
}

// NewClient returns a client for another server, at a public address only; Timeout covers the answer
// read, MaxBytes bounds it decompressed. Make it once and reuse it: it keeps its connections.
func NewClient(options CallOptions) *http.Client {
	return outgoing.NewClient(options.Timeout, options.MaxBytes)
}
