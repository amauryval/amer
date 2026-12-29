package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const (
	abortBound      = 30 * time.Second
	uploadParameter = "uploadId"
)

type completedPart struct {
	PartNumber int
	ETag       string
}

// putParts sends a multipart upload, aborted on any failure so that no part stays stored.
func (b *Bucket) putParts(ctx context.Context, key string, first []byte, rest *partReader) (err error) {
	upload, err := b.startUpload(ctx, key)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, b.abortUpload(ctx, key, upload))
		}
	}()
	var sent []completedPart
	for part, last := first, false; ; {
		done, err := b.sendPart(ctx, key, upload, len(sent)+1, part)
		if err != nil {
			return err
		}
		sent = append(sent, done)
		if last {
			return b.completeUpload(ctx, key, upload, sent)
		}
		if len(sent) == b.maxParts {
			return fmt.Errorf("s3: put: content longer than %d parts of %d bytes", b.maxParts, b.partSize)
		}
		if part, last, err = rest.next(); err != nil {
			return err
		}
	}
}

func (b *Bucket) startUpload(ctx context.Context, key string) (string, error) {
	var started struct {
		XMLName  struct{} `xml:"InitiateMultipartUploadResult"`
		UploadID string   `xml:"UploadId"`
	}
	c := call{operation: "start upload", method: http.MethodPost, key: key, query: map[string]string{"uploads": ""}}
	err := b.exchange(ctx, c, func(_ http.Header, content []byte) error {
		if err := b.decode(c.operation, content, &started); err != nil {
			return err
		}
		if started.UploadID == "" {
			return fmt.Errorf("s3: %s: no upload identifier", c.operation)
		}
		return nil
	})
	return started.UploadID, err
}

func (b *Bucket) sendPart(ctx context.Context, key, upload string, number int, body []byte) (completedPart, error) {
	sent := completedPart{PartNumber: number}
	c := call{
		operation: "send part", method: http.MethodPut, key: key, body: body,
		query: map[string]string{"partNumber": strconv.Itoa(number), uploadParameter: upload},
	}
	err := b.exchange(ctx, c, func(header http.Header, _ []byte) error {
		if sent.ETag = header.Get("ETag"); sent.ETag == "" {
			return fmt.Errorf("s3: %s: no ETag", c.operation)
		}
		return nil
	})
	return sent, err
}

func (b *Bucket) completeUpload(ctx context.Context, key, upload string, parts []completedPart) error {
	body, err := xml.Marshal(struct {
		XMLName xml.Name        `xml:"CompleteMultipartUpload"`
		Parts   []completedPart `xml:"Part"`
	}{Parts: parts})
	if err != nil {
		return fmt.Errorf("s3: complete upload: %w", err)
	}
	c := call{
		operation: "complete upload", method: http.MethodPost, key: key, body: body,
		query: map[string]string{uploadParameter: upload},
	}
	return b.exchange(ctx, c, func(_ http.Header, content []byte) error {
		return b.completion(c.operation, content)
	})
}

// completion reads the answer of a completion, which may be an error under the status 200.
func (b *Bucket) completion(operation string, content []byte) error {
	var answer struct{ XMLName xml.Name }
	if err := b.decode(operation, content, &answer); err != nil {
		return err
	}
	switch answer.XMLName.Local {
	case "CompleteMultipartUploadResult":
		return nil
	case "Error":
		return b.failure(operation, http.StatusOK, content)
	}
	return fmt.Errorf("s3: %s: unexpected answer %q", operation, answer.XMLName.Local)
}

// abortUpload outlives the cancel of the upload, for a bounded time.
func (b *Bucket) abortUpload(ctx context.Context, key, upload string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), abortBound)
	defer cancel()
	c := call{operation: "abort upload", method: http.MethodDelete, key: key, query: map[string]string{uploadParameter: upload}}
	return b.exchange(ctx, c, func(http.Header, []byte) error { return nil })
}
