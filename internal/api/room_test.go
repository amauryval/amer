package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/store"
)

type fakeContents struct {
	keepErr error
	keeping bool
}

func (c *fakeContents) Keep(io.Reader, string) (store.FileData, error) {
	c.keeping = true
	defer func() { c.keeping = false }()
	return store.FileData{}, c.keepErr
}

func (c *fakeContents) Open(string) (io.ReadSeekCloser, error) {
	return nil, store.ErrNotFound
}

func (c *fakeContents) Reduce(context.Context, string, int) (files.Image, bool, error) {
	return files.Image{}, false, nil
}

func (c *fakeContents) Remove(string) error {
	return nil
}

type roomSpy struct {
	err              error
	contents         *fakeContents
	size             int64
	releases         int
	keepingAtRelease bool
}

func (r *roomSpy) room(size int64) (func(), error) {
	r.size = size
	if r.err != nil {
		return nil, r.err
	}
	return func() {
		r.releases++
		r.keepingAtRelease = r.contents.keeping
	}, nil
}

func Test_server_room(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		target   string
		length   int64
		wantSize int64
	}{
		{name: "a new file with its length", method: http.MethodPost, target: "/api/files?name=a.png", length: 5, wantSize: 5},
		{name: "a new file with an unknown length", method: http.MethodPost, target: "/api/files?name=a.png", length: -1, wantSize: 1 << 20},
		{name: "a replacement", method: http.MethodPut, target: "/api/files/a?_version=1", length: 7, wantSize: 7},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &roomSpy{err: disk.ErrFull}
			handler, dir, _ := setupFileAPI(t, Config{Room: spy.room})

			rec := serve(handler, unreadRequest(t, c.method, c.target, c.length))

			assert.Equal(t, http.StatusInsufficientStorage, rec.Code)
			assert.JSONEq(t, `{"code":"disk_full"}`, rec.Body.String())
			assert.Equal(t, c.wantSize, spy.size)
			assert.Equal(t, 0, spy.releases)
			assertNoContents(t, dir)
		})
	}
}

func Test_server_room_keep(t *testing.T) {
	cases := []struct {
		name       string
		keepErr    error
		wantStatus int
		wantBody   string
	}{
		{name: "a content kept", wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "a content the disk refused", keepErr: fmt.Errorf("write: %w", syscall.ENOSPC),
			wantStatus: http.StatusInsufficientStorage, wantBody: `{"code":"disk_full"}`},
		{name: "a content that failed", keepErr: errors.New("boom"),
			wantStatus: http.StatusInternalServerError, wantBody: `{"code":"internal"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := &fakeContents{keepErr: c.keepErr}
			spy := &roomSpy{contents: contents}
			handler, _, _ := setupFileAPI(t, Config{Room: spy.room, Contents: contents})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/files?name=a.png", "hello", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, 1, spy.releases)
			assert.False(t, spy.keepingAtRelease)
		})
	}
}

func Test_server_maxFileBytes(t *testing.T) {
	limit := int64(4)
	handler, _, _ := setupFileAPI(t, Config{MaxFileBytes: func() int64 { return limit }})

	refused := serve(handler, setupRequest(t, http.MethodPost, "/api/files?name=a.png", "hello", nil))
	limit = 1 << 20
	accepted := serve(handler, setupRequest(t, http.MethodPost, "/api/files?name=a.png", "hello", nil))

	assert.Equal(t, http.StatusRequestEntityTooLarge, refused.Code)
	assert.JSONEq(t, `{"code":"too_large"}`, refused.Body.String())
	assert.Equal(t, http.StatusCreated, accepted.Code)
	assert.JSONEq(t, `{"item":{"id":"a"}}`, accepted.Body.String())
}
