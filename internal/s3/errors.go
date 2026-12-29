package s3

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
)

const errorBound = 4 << 10

// responseError is a failure the storage answered.
type responseError struct {
	operation     string
	status        int
	code, message string
}

// Error tells the operation, the status and what the storage said.
func (e *responseError) Error() string {
	return fmt.Sprintf("s3: %s: status %d %s: %s", e.operation, e.status, e.code, e.message)
}

// Is makes an absent object a fs.ErrNotExist; an absent bucket is not one.
func (e *responseError) Is(target error) bool {
	return target == fs.ErrNotExist && e.code == "NoSuchKey"
}

// transportError is a request or an answer lost on the way.
type transportError struct {
	operation string
	cause     error
}

// Error tells the operation and the cause.
func (e *transportError) Error() string { return fmt.Sprintf("s3: %s: %s", e.operation, e.cause) }

// Unwrap gives the cause.
func (e *transportError) Unwrap() error { return e.cause }

func retriable(err error) bool {
	var lost *transportError
	if errors.As(err, &lost) {
		return true
	}
	var answered *responseError
	if !errors.As(err, &answered) {
		return false
	}
	switch answered.code {
	case "RequestTimeout", "SlowDown", "InternalError", "ServiceUnavailable":
		return true
	}
	return answered.status >= http.StatusInternalServerError || answered.status == http.StatusTooManyRequests
}

// failure reads the XML of an error, the keys struck out should the storage repeat them.
func (b *Bucket) failure(operation string, status int, content []byte) *responseError {
	var said struct {
		Code    string
		Message string
	}
	if err := xml.Unmarshal(content, &said); err != nil {
		said.Code, said.Message = "", ""
	}
	hide := strings.NewReplacer(b.settings.SecretKey, "***", b.settings.AccessKey, "***")
	return &responseError{operation, status, hide.Replace(said.Code), hide.Replace(said.Message)}
}

func (b *Bucket) answerFailure(operation string, response *http.Response) error {
	content, err := io.ReadAll(io.LimitReader(response.Body, errorBound))
	if err != nil {
		content = nil
	}
	return b.failure(operation, response.StatusCode, content)
}
