package s3

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	retries     = 3
	answerBound = 8 << 20
)

// call is one request: on an object of the bucket, or on the bucket itself when the key is empty.
type call struct {
	operation, method, key string
	query                  map[string]string
	body                   []byte
}

// once sends the request and returns a successful answer, its body left to the caller.
func (b *Bucket) once(ctx context.Context, c call) (*http.Response, error) {
	path := "/" + b.settings.Bucket
	if c.key != "" {
		path += "/" + c.key
	}
	address := &url.URL{
		Scheme: b.scheme, Host: b.host,
		Path: path, RawPath: uriEncode(path, true), RawQuery: canonicalQuery(c.query),
	}
	request, err := http.NewRequestWithContext(ctx, c.method, address.String(), bytes.NewReader(c.body))
	if err != nil {
		return nil, fmt.Errorf("s3: %s: %w", c.operation, err)
	}
	sign(request, c.body, b.settings, time.Now())
	response, err := b.client.Do(request)
	if err != nil {
		return nil, &transportError{c.operation, err}
	}
	if response.StatusCode/100 != 2 {
		defer func() { _ = response.Body.Close() }()
		return nil, b.answerFailure(c.operation, response)
	}
	return response, nil
}

// retry runs the attempt again after a passing failure, pausing twice as long each time.
func (b *Bucket) retry(ctx context.Context, attempt func() error) error {
	pause := b.pause
	for tried := 0; ; tried++ {
		err := attempt()
		if err == nil || tried == retries || ctx.Err() != nil || !retriable(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: %w", ctx.Err(), err)
		case <-time.After(pause):
		}
		pause *= 2
	}
}

// exchange sends a request whose answer is read whole, as part of each attempt.
func (b *Bucket) exchange(ctx context.Context, c call, read func(http.Header, []byte) error) error {
	return b.retry(ctx, func() error {
		response, err := b.once(ctx, c)
		if err != nil {
			return err
		}
		defer func() { _ = response.Body.Close() }()
		content, err := io.ReadAll(io.LimitReader(response.Body, answerBound))
		if err != nil {
			return &transportError{c.operation, err}
		}
		return read(response.Header, content)
	})
}

func (b *Bucket) decode(operation string, content []byte, into any) error {
	if err := xml.Unmarshal(content, into); err != nil {
		return fmt.Errorf("s3: %s: unreadable answer: %w", operation, err)
	}
	return nil
}
