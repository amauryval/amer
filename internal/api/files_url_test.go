package api

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type fileRecords struct {
	included store.Included
}

func (f fileRecords) List(context.Context, string, rules.Who, url.Values) (store.Page, error) {
	return store.Page{Items: []store.Record{}, Included: f.included}, nil
}

func (f fileRecords) Find(context.Context, string, string, rules.Who, url.Values) (store.Item, error) {
	return store.Item{Item: store.Record{"id": "x"}, Included: f.included}, nil
}

type urlFiles struct {
	*fakeFiles
}

func setupFileRecord() store.Record {
	return store.Record{"id": "f1", schema.FileDigest: "d1"}
}

func (f urlFiles) ListFiles(context.Context, url.Values) (store.Page, error) {
	return store.Page{Items: []store.Record{setupFileRecord()}}, nil
}

func (f urlFiles) CreateFile(context.Context, rules.Who, store.NewFile) (store.Record, error) {
	return setupFileRecord(), nil
}

func (f urlFiles) UpdateFile(context.Context, rules.Who, string, int64, store.FileEdit) (store.Record, error) {
	return setupFileRecord(), nil
}

func Test_server_file_urls(t *testing.T) {
	const file = `"f1":{"id":"f1","digest":"d1","url":"/api/files/f1?v=d1"}`
	cases := []struct {
		name     string
		base     string
		target   string
		included store.Included
		wantBody string
	}{
		{name: "a file included of the main API", target: "/api/table/things/x",
			included: store.Included{schema.FilesTable: {"f1": {"id": "f1", schema.FileDigest: "d1"}}},
			wantBody: `{"item":{"id":"x"},"included":{"_files":{` + file + `}}}`},
		{name: "a file included under a prefix", base: "/x", target: "/x/api/table/things/x",
			included: store.Included{schema.FilesTable: {"f1": {"id": "f1", schema.FileDigest: "d1"}}},
			wantBody: `{"item":{"id":"x"},"included":{"_files":{"f1":{"id":"f1","digest":"d1","url":"/x/api/files/f1?v=d1"}}}}`},
		{name: "a file included of a named API", target: "/shop/api/table/things/x",
			included: store.Included{schema.FilesTable: {"f1": {"id": "f1", schema.FileDigest: "d1"}}},
			wantBody: `{"item":{"id":"x"},"included":{"_files":{` + file + `}}}`},
		{name: "a link keeps its own url", target: "/api/table/things/x",
			included: store.Included{schema.FilesTable: {"l1": {"id": "l1", schema.FileURL: "https://example.com/a"}}},
			wantBody: `{"item":{"id":"x"},"included":{"_files":{"l1":{"id":"l1","url":"https://example.com/a"}}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := setupShop(callerAdmin)
			n.base, n.records = c.base, fileRecords{included: c.included}

			rec := serve(n.handler(t), setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_file_urls_written(t *testing.T) {
	const wantFile = `{"id":"f1","digest":"d1","url":"/api/files/f1?v=d1"}`
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "the files listed", method: http.MethodGet, target: "/api/files", wantStatus: http.StatusOK,
			wantBody: `{"items":[` + wantFile + `],"next":null}`},
		{name: "a file sent", method: http.MethodPost, target: "/api/files?name=a.png", body: "hello",
			wantStatus: http.StatusCreated, wantBody: `{"item":` + wantFile + `}`},
		{name: "a file replaced", method: http.MethodPut, target: "/api/files/f1?_version=1", body: "hello",
			wantStatus: http.StatusOK, wantBody: `{"item":` + wantFile + `}`},
		{name: "a file updated", method: http.MethodPatch, target: "/api/files/f1", body: `{"_version":1,"name":"b.png"}`,
			wantStatus: http.StatusOK, wantBody: `{"item":` + wantFile + `}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _, _ := setupFileAPI(t, Config{Files: urlFiles{&fakeFiles{}}})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}
