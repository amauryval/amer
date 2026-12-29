// Package s3 sends, reads, lists and removes the objects of one bucket of an S3 storage (ADR-0030).
package s3

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Settings is where a bucket is and how to sign in to it.
type Settings struct {
	Endpoint, Bucket, Region, Prefix, AccessKey, SecretKey string
}

const (
	defaultRegion = "us-east-1"
	partSize      = 16 << 20
	maxParts      = 10000
	retryPause    = 500 * time.Millisecond
	idleBound     = 2 * time.Minute
)

// Bucket is one bucket of a storage, its objects named under the prefix of the settings.
type Bucket struct {
	scheme, host string
	settings     Settings
	client       *http.Client
	pause        time.Duration
	partSize     int
	maxParts     int
}

// New checks the settings; nothing is sent to the storage.
func New(settings Settings) (*Bucket, error) {
	endpoint, err := parseEndpoint(settings.Endpoint)
	if err != nil {
		return nil, err
	}
	if settings.Bucket == "" || strings.Contains(settings.Bucket, "/") {
		return nil, errors.New("s3: the bucket is missing or holds a slash")
	}
	if settings.AccessKey == "" || settings.SecretKey == "" {
		return nil, errors.New("s3: the access key or the secret key is missing")
	}
	if settings.Region == "" {
		settings.Region = defaultRegion
	}
	if prefix := strings.Trim(settings.Prefix, "/"); prefix != "" {
		settings.Prefix = prefix + "/"
	} else {
		settings.Prefix = ""
	}
	return &Bucket{
		scheme:   endpoint.Scheme,
		host:     endpoint.Host,
		settings: settings,
		client:   newClient(idleBound),
		pause:    retryPause,
		partSize: partSize,
		maxParts: maxParts,
	}, nil
}

// parseEndpoint never repeats the address in its failure: it may hold a password.
func parseEndpoint(address string) (*url.URL, error) {
	endpoint, err := url.Parse(address)
	if err != nil ||
		(endpoint.Scheme != "http" && endpoint.Scheme != "https") ||
		endpoint.Host == "" || endpoint.User != nil ||
		(endpoint.Path != "" && endpoint.Path != "/") ||
		strings.ContainsAny(address, "?#") {
		return nil, errors.New("s3: the endpoint must be http or https, a host and nothing else")
	}
	return endpoint, nil
}
