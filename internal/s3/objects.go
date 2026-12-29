package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

// Object is one object of the bucket, named without the prefix.
type Object struct {
	Name     string
	Size     int64
	Modified time.Time
}

// objectCall is a call on the object of that name, refused when empty: it would reach the bucket.
func (b *Bucket) objectCall(operation, method, name string) (call, error) {
	if name == "" {
		return call{}, fmt.Errorf("s3: %s: empty name", operation)
	}
	return call{operation: operation, method: method, key: b.settings.Prefix + name}, nil
}

// Get returns the content of an object, or fs.ErrNotExist. The caller closes it.
func (b *Bucket) Get(ctx context.Context, name string) (io.ReadCloser, error) {
	c, err := b.objectCall("get", http.MethodGet, name)
	if err != nil {
		return nil, err
	}
	var content io.ReadCloser
	err = b.retry(ctx, func() error {
		response, err := b.once(ctx, c)
		if err != nil {
			return err
		}
		content = response.Body
		return nil
	})
	return content, err
}

// Remove removes an object; one that is absent is no failure.
func (b *Bucket) Remove(ctx context.Context, name string) error {
	c, err := b.objectCall("remove", http.MethodDelete, name)
	if err != nil {
		return err
	}
	err = b.exchange(ctx, c, func(http.Header, []byte) error { return nil })
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

type listPage struct {
	XMLName  struct{} `xml:"ListBucketResult"`
	Contents []struct {
		Key          string
		Size         int64
		LastModified time.Time
	}
	IsTruncated           bool
	NextContinuationToken string
}

// List returns every object under the prefix.
func (b *Bucket) List(ctx context.Context) ([]Object, error) {
	var objects []Object
	token := ""
	for {
		page, err := b.listPage(ctx, token)
		if err != nil {
			return nil, err
		}
		for _, held := range page.Contents {
			name := strings.TrimPrefix(held.Key, b.settings.Prefix)
			objects = append(objects, Object{Name: name, Size: held.Size, Modified: held.LastModified})
		}
		if !page.IsTruncated {
			return objects, nil
		}
		if page.NextContinuationToken == "" || page.NextContinuationToken == token {
			return nil, errors.New("s3: list: a truncated page without a new continuation token")
		}
		token = page.NextContinuationToken
	}
}

func (b *Bucket) listPage(ctx context.Context, token string) (listPage, error) {
	query := map[string]string{"list-type": "2"}
	if b.settings.Prefix != "" {
		query["prefix"] = b.settings.Prefix
	}
	if token != "" {
		query["continuation-token"] = token
	}
	var page listPage
	err := b.exchange(ctx, call{operation: "list", method: http.MethodGet, query: query},
		func(_ http.Header, content []byte) error {
			page = listPage{}
			return b.decode("list", content, &page)
		})
	return page, err
}
