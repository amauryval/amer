package api

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	columnsTarget = "/api/files/a/columns"
	rowsTarget    = "/api/files/a/rows"
	correctedJSON = `["text","integer","decimal","boolean","date","instant"]`
	typesValues   = `{"values":` + correctedJSON + `}`
	columnsBody   = `{"columns":[{"name":"code","type":"text","found":"integer"}],"rows":3}`
	pageBody      = `{"items":[{"code":"1"}],"next":"c"}`
)

type fakeDataFiles struct {
	table    datafile.Table
	page     datafile.Page
	err      error
	checkErr error
	src      datafile.Source
	tried    map[string]schema.Type
	params   url.Values
	names    []string
	hold     func() // called by a reading of the rows, nil for none
}

func (f *fakeDataFiles) Columns(_ context.Context, src datafile.Source, tried map[string]schema.Type) (datafile.Table, error) {
	f.src, f.tried = src, tried
	return f.table, f.err
}

func (f *fakeDataFiles) Rows(_ context.Context, src datafile.Source, params url.Values) (datafile.Page, error) {
	if f.hold != nil {
		f.hold()
		return f.page, f.err
	}
	f.src, f.params = src, params
	return f.page, f.err
}

func (f *fakeDataFiles) CheckCorrections(_ context.Context, src datafile.Source, names []string) error {
	f.src, f.names = src, names
	return f.checkErr
}

func setupFoundFile(link bool) store.FoundFile {
	typ := "text/csv"
	if link {
		typ = "link/video"
	}
	return store.FoundFile{
		Record:  store.Record{schema.FileDigest: "d", schema.FileType: typ},
		Content: "c",
		Columns: map[string]schema.Type{"code": schema.Text},
		Link:    link,
	}
}

func setupDataFileAPI(t *testing.T, files *fakeFiles, dataFiles *fakeDataFiles) http.Handler {
	t.Helper()
	handler, _, _ := setupFileAPI(t, Config{SignIn: &fakeSignIn{caller: callerAdmin}, Files: files, DataFiles: dataFiles})
	return handler
}

func Test_server_fileColumns(t *testing.T) {
	table := datafile.Table{Columns: []datafile.Column{{Name: "code", Type: schema.Text, Found: schema.Integer}}, Rows: 3}
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "a table", target: columnsTarget, wantStatus: http.StatusOK, wantBody: columnsBody},
		{name: "a type not corrected", target: columnsTarget + "?types[code]=inconnu", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"types[code]","code":"values","params":` + typesValues + `}`)},
		{name: "another parameter", target: columnsTarget + "?x=1", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
		{name: "an unknown as", target: columnsTarget + "?as=nobody", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupDataFileAPI(t, &fakeFiles{found: setupFoundFile(false)}, &fakeDataFiles{table: table})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileColumns_passes(t *testing.T) {
	cases := []struct {
		name     string
		link     bool
		wantType string
	}{
		{name: "a content", wantType: "text/csv"},
		{name: "a link", link: true, wantType: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := &fakeFiles{found: setupFoundFile(c.link)}
			dataFiles := &fakeDataFiles{}
			handler := setupDataFileAPI(t, files, dataFiles)

			rec := serve(handler, setupRequest(t, http.MethodGet, columnsTarget+"?types[code]=integer", "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "a", files.id)
			assert.Equal(t, rightsOf(callerAdmin), files.who)
			assert.Equal(t, map[string]schema.Type{"code": schema.Integer}, dataFiles.tried)
			assert.Equal(t, datafile.Source{Content: "c", Digest: "d", Type: c.wantType,
				Corrections: map[string]schema.Type{"code": schema.Text}}, dataFiles.src)
		})
	}
}

func Test_server_fileRows(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "a page", target: rowsTarget, wantStatus: http.StatusOK, wantBody: pageBody},
		{name: "an unknown as", target: rowsTarget + "?as=nobody", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page := datafile.Page{Items: []map[string]any{{"code": "1"}}, Next: pointerTo("c")}
			handler := setupDataFileAPI(t, &fakeFiles{found: setupFoundFile(false)}, &fakeDataFiles{page: page})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileRows_passes(t *testing.T) {
	cases := []struct {
		name   string
		target string
		params url.Values
		who    rules.Who
	}{
		{name: "as given", target: rowsTarget + "?as=visitor&limit=5&sort=-code&filter[code]=1&cursor=c",
			params: url.Values{"as": {"visitor"}, "limit": {"5"}, "sort": {"-code"}, "filter[code]": {"1"}, "cursor": {"c"}},
			who:    rules.Who{}},
		{name: "as absent", target: rowsTarget + "?limit=5&sort=-code&filter[code]=1",
			params: url.Values{"limit": {"5"}, "sort": {"-code"}, "filter[code]": {"1"}},
			who:    rightsOf(callerAdmin)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := &fakeFiles{found: setupFoundFile(false)}
			dataFiles := &fakeDataFiles{}
			handler := setupDataFileAPI(t, files, dataFiles)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.params, dataFiles.params)
			assert.Equal(t, c.who, files.who)
			assert.Equal(t, "c", dataFiles.src.Content)
		})
	}
}

func Test_server_dataFileFailures(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "a file of another format", err: &datafile.Failure{Code: datafile.CodeUnreadable,
			Params: map[string]any{"reason": "format"}},
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"unreadable_data","params":{"reason":"format"}}`},
		{name: "a broken content hides its cause", err: errors.Join(errors.New("parquet footer of /data/secret is broken"),
			&datafile.Failure{Code: datafile.CodeUnreadable, Params: map[string]any{"reason": "content"}}),
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"unreadable_data","params":{"reason":"content"}}`},
		{name: "a reading too long", err: &datafile.Failure{Code: datafile.CodeTooLong},
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"too_long"}`},
		{name: "the readers unavailable", err: datafile.ErrUnavailable,
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
		{name: "the content gone", err: fs.ErrNotExist,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		for _, target := range []string{columnsTarget, rowsTarget} {
			t.Run(c.name+" "+target, func(t *testing.T) {
				handler := setupDataFileAPI(t, &fakeFiles{found: setupFoundFile(false)}, &fakeDataFiles{err: c.err})

				rec := serve(handler, setupRequest(t, http.MethodGet, target, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			})
		}
	}
}

func Test_server_updateFile_columns(t *testing.T) {
	integer := schema.Integer
	cases := []struct {
		name       string
		body       string
		checkErr   error
		wantStatus int
		wantBody   string
		want       store.FileEdit
		wantNames  []string
	}{
		{name: "a correction", body: `{"_version":1,"columns":{"code":"integer"}}`,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`,
			want:      store.FileEdit{Columns: map[string]*schema.Type{"code": &integer}},
			wantNames: []string{"code"}},
		{name: "null gives back the type found", body: `{"_version":1,"columns":{"code":null}}`,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`,
			want:      store.FileEdit{Columns: map[string]*schema.Type{"code": nil}},
			wantNames: []string{"code"}},
		{name: "columns not an object", body: `{"_version":1,"columns":"integer"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"columns","code":"type","params":{"type":"object"}}`)},
		{name: "no column", body: `{"_version":1,"columns":{}}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"columns","code":"required"}`)},
		{name: "a column not a text", body: `{"_version":1,"columns":{"code":5}}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"columns.code","code":"type","params":{"type":"string"}}`)},
		{name: "a type not corrected", body: `{"_version":1,"columns":{"code":"inconnu"}}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"columns.code","code":"values","params":` + typesValues + `}`)},
		{name: "refused by the reader", body: `{"_version":1,"columns":{"code":"integer"}}`,
			checkErr: &store.InvalidError{Problems: []schema.Problem{{Path: "columns.code", Code: schema.CodeType,
				Params: map[string]any{"type": "integer"}}}},
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"columns.code","code":"type","params":{"type":"integer"}}`),
			wantNames: []string{"code"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := &fakeFiles{found: setupFoundFile(false)}
			dataFiles := &fakeDataFiles{checkErr: c.checkErr}
			handler := setupDataFileAPI(t, files, dataFiles)

			rec := serve(handler, setupRequest(t, http.MethodPatch, "/api/files/a", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, c.wantNames, dataFiles.names)
			assert.Equal(t, c.want, files.edit)
		})
	}
}

func Test_server_fileRowsApart(t *testing.T) {
	entered, release := make(chan struct{}, readingsEach), make(chan struct{})
	var holding atomic.Bool
	holding.Store(true)
	fake := &fakeDataFiles{hold: func() {
		if holding.Load() {
			entered <- struct{}{}
			<-release
		}
	}}
	handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: callerVisitor}, DataFiles: fake,
		Files: &fakeFiles{found: setupFoundFile(false)}})
	var wg sync.WaitGroup
	t.Cleanup(func() { close(release); wg.Wait() })
	for range readingsEach {
		req := requestFrom(t, http.MethodGet, rowsTarget, limitAddress)
		wg.Go(func() { serve(handler, req) })
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("a reading did not start")
		}
	}
	holding.Store(false)

	assert.Equal(t, http.StatusOK, serve(handler, requestFrom(t, http.MethodGet, rowsTarget, otherAddress)).Code)
}
