package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	exportTarget   = "/api/table/items/export"
	exportCSV      = exportTarget + "?format=csv"
	exportWait     = 5 * time.Second
	exportsPerMin  = 10
	exportsPerOne  = 5
	exportCSVHead  = "\ufeffname,amount\n"
	exportCSVBreak = "a,2.5\n"
)

var (
	exportName    = &schema.Field{Name: "name", Type: schema.Text}
	exportAmount  = &schema.Field{Name: "amount", Type: schema.Decimal}
	exportPlace   = &schema.Field{Name: "place", Type: schema.Geometry, SRID: 4326}
	exportColumns = []rules.ExportColumn{{Name: "name", Field: exportName}, {Name: "amount", Field: exportAmount}}
	placeColumn   = rules.ExportColumn{Name: "place", Field: exportPlace}
	placedQuery   = &rules.ExportQuery{Columns: append(slices.Clone(exportColumns), placeColumn), Geometries: []rules.ExportColumn{placeColumn}, SRID: 1234}
)

type fakeExports struct {
	err     error
	failing error
	query   *rules.ExportQuery
	rows    [][]any
	table   string
	who     rules.Who
	params  url.Values
	entered chan struct{}
	hold    chan struct{}
	passing atomic.Bool // the next ones are not held
}

func (f *fakeExports) Export(ctx context.Context, table string, who rules.Who, params url.Values,
	fn func(context.Context, store.Export) error,
) error {
	f.table, f.who, f.params = table, who, params
	if f.entered != nil && !f.passing.Load() {
		f.entered <- struct{}{}
		select {
		case <-f.hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if f.err != nil {
		return f.err
	}
	query := f.query
	if query == nil {
		query = &rules.ExportQuery{Columns: exportColumns}
	}
	return fn(ctx, store.Export{Query: query, Each: f.each, Count: func(context.Context) (int64, error) { return int64(len(f.rows)), nil }})
}

func (f *fakeExports) each(_ context.Context, _ []rules.ExportColumn, visit func([]any) error) error {
	for _, row := range f.rows {
		if err := visit(row); err != nil {
			return err
		}
	}
	return f.failing
}

func setupExports(t *testing.T, caller auth.Caller, exports *fakeExports) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: caller}, Exports: exports})
	return handler
}

// holdExports holds an export for each address given, until the function returned is called.
func holdExports(t *testing.T, handler http.Handler, exports *fakeExports, addresses []string) func() {
	t.Helper()
	exports.entered, exports.hold = make(chan struct{}, len(addresses)), make(chan struct{})
	var wg sync.WaitGroup
	var once sync.Once
	release := func() {
		once.Do(func() { close(exports.hold) })
		wg.Wait()
	}
	t.Cleanup(release)
	for _, address := range addresses {
		req := requestFrom(t, http.MethodGet, exportCSV, address)
		wg.Add(1)
		go func() {
			defer wg.Done()
			serve(handler, req)
		}()
		select {
		case <-exports.entered:
		case <-time.After(exportWait):
			t.Fatal("an export held did not start")
		}
	}
	return release
}

func Test_server_exportAsList(t *testing.T) {
	cases := []struct {
		name   string
		caller auth.Caller
	}{
		{name: "a visitor not allowed to list", caller: callerVisitor},
		{name: "an unknown table", caller: callerAdmin},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller},
				Records: &fakeRecords{err: store.ErrNotFound}, Exports: &fakeExports{err: store.ErrNotFound}})

			list := serve(handler, setupRequest(t, http.MethodGet, "/api/table/items", "", nil))
			export := serve(handler, setupRequest(t, http.MethodGet, exportCSV, "", nil))

			assert.Equal(t, http.StatusNotFound, list.Code)
			assert.Equal(t, list.Code, export.Code)
			assert.JSONEq(t, `{"code":"not_found"}`, export.Body.String())
		})
	}
}

func Test_server_exportAsked(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		wantWho    rules.Who
		wantParams url.Values
	}{
		{name: "the filters, search and sort forwarded", caller: callerVisitor, wantWho: rules.Who{},
			target:     exportCSV + "&filter[name]=a&search=b&search_in=name&sort=name&fields=name,amount",
			wantParams: url.Values{"filter[name]": {"a"}, "search": {"b"}, "search_in": {"name"}, "sort": {"name"}, "fields": {"name,amount"}}},
		{name: "an administrator", target: exportCSV, caller: callerAdmin, wantWho: rightsOf(callerAdmin),
			wantParams: url.Values{}},
		{name: "an administrator as a visitor", target: exportCSV + "&as=visitor", caller: callerAdmin, wantWho: rules.Who{},
			wantParams: url.Values{"as": {"visitor"}}},
		{name: "raw and separator taken for a CSV", target: exportCSV + "&raw=true&separator=semicolon", caller: callerVisitor,
			wantWho: rules.Who{}, wantParams: url.Values{}},
		{name: "raw kept for another format", target: exportTarget + "?format=geojson&raw=true", caller: callerVisitor,
			wantWho: rules.Who{}, wantParams: url.Values{"raw": {"true"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exports := &fakeExports{}
			handler := setupExports(t, c.caller, exports)

			serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, "items", exports.table)
			assert.Equal(t, c.wantWho, exports.who)
			assert.Equal(t, c.wantParams, exports.params)
		})
	}
}

func Test_server_exportParams(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		query    *rules.ExportQuery
		wantBody string
	}{
		{name: "a projection not known", target: exportCSV + "&srid=1234", query: placedQuery,
			wantBody: `{"code":"unknown_srid","params":{"srid":1234}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: callerAdmin},
				Exports:   &fakeExports{query: c.query},
				Projector: &fakeProjector{err: &tiles.UnknownProjectionError{SRID: 1234}}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_exportCSV(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		wantBody string
	}{
		{name: "the default separator", target: exportCSV, wantBody: exportCSVHead + exportCSVBreak},
		{name: "the semicolon", target: exportCSV + "&separator=semicolon", wantBody: "\ufeffname;amount\na;2,5\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exports := &fakeExports{rows: [][]any{{"a", 2.5}}}
			handler := setupExports(t, callerAdmin, exports)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "text/csv; charset=utf-8", rec.Header().Get("Content-Type"))
			assert.Equal(t, "attachment; filename=items-"+time.Now().UTC().Format(time.DateOnly)+".csv",
				rec.Header().Get("Content-Disposition"))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_exportCount(t *testing.T) {
	for _, c := range []struct {
		caller auth.Caller
		want   string
	}{{callerAdmin, "1"}, {callerVisitor, ""}} {
		handler := setupExports(t, c.caller, &fakeExports{rows: [][]any{{"a", 2.5}}})
		req := setupRequest(t, http.MethodHead, exportCSV, "", map[string]string{"Prefer": "count=exact"})
		head := serve(handler, req)
		require.Equal(t, http.StatusOK, head.Code)
		assert.Equal(t, c.want, head.Header().Get("X-Total-Count"))
		assert.Empty(t, head.Body.String())
	}
}

func Test_server_exportHead(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "a good request", wantStatus: http.StatusOK},
		{name: "a table not found", err: store.ErrNotFound, wantStatus: http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupExports(t, callerAdmin, &fakeExports{err: c.err, rows: [][]any{{"a", 2.5}}})

			head := serve(handler, setupRequest(t, http.MethodHead, exportCSV, "", nil))
			get := serve(handler, setupRequest(t, http.MethodGet, exportCSV, "", nil))

			assert.Equal(t, c.wantStatus, head.Code)
			assert.Equal(t, get.Code, head.Code)
			if c.wantStatus == http.StatusOK {
				assert.Empty(t, head.Body.String())
			}
		})
	}
}

func Test_server_exportPlaces(t *testing.T) {
	slow := slices.Repeat([]string{limitAddress}, exportsPerOne)
	full := make([]string, exportsAtOnce)
	for i := range full {
		full[i] = fmt.Sprintf("10.0.0.%d:1", i+1)
	}
	cases := []struct {
		name       string
		held       []string
		caller     auth.Caller
		method     string
		address    string
		released   bool
		wantStatus int
	}{
		{name: "one more of an address receiving its share", held: slow, caller: callerVisitor, method: http.MethodGet,
			address: limitAddress, wantStatus: http.StatusTooManyRequests},
		{name: "its HEAD", held: slow, caller: callerVisitor, method: http.MethodHead,
			address: limitAddress, wantStatus: http.StatusTooManyRequests},
		{name: "another address meanwhile", held: slow, caller: callerVisitor, method: http.MethodGet,
			address: otherAddress, wantStatus: http.StatusOK},
		{name: "the same address once released", held: slow, caller: callerVisitor, method: http.MethodGet,
			address: limitAddress, released: true, wantStatus: http.StatusOK},
		{name: "an address while all are held", held: full, caller: callerVisitor, method: http.MethodGet,
			address: otherAddress, wantStatus: http.StatusTooManyRequests},
		{name: "the administrator while all are held", held: full, caller: callerAdmin, method: http.MethodGet,
			address: otherAddress, wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exports := &fakeExports{}
			signIn := &fakeSignIn{caller: callerVisitor}
			handler, _ := setupAPI(t, Config{SignIn: signIn, Exports: exports})

			serve(handler, requestFrom(t, http.MethodHead, exportCSV, limitAddress))
			release := holdExports(t, handler, exports, c.held)
			signIn.caller = c.caller
			if c.released {
				release()
			}
			exports.passing.Store(true)
			rec := serve(handler, requestFrom(t, c.method, exportCSV, c.address))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantStatus == http.StatusTooManyRequests {
				assert.NotEmpty(t, rec.Header().Get("Retry-After"))
			}
		})
	}
}

func Test_server_exportLimit(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		address    string
		wantStatus int
	}{
		{name: "the eleventh of one address", caller: callerVisitor, address: limitAddress,
			wantStatus: http.StatusTooManyRequests},
		{name: "another address", caller: callerVisitor, address: otherAddress, wantStatus: http.StatusOK},
		{name: "an administrator of the same address", caller: callerAdmin, address: limitAddress,
			wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			signIn := &fakeSignIn{caller: callerVisitor}
			handler := setupLimited(t, &now, limitRate, Config{SignIn: signIn, Exports: &fakeExports{}})
			for range exportsPerMin {
				rec := serve(handler, requestFrom(t, http.MethodGet, exportCSV, limitAddress))
				require.Equal(t, http.StatusOK, rec.Code)
			}
			signIn.caller = c.caller

			rec := serve(handler, requestFrom(t, http.MethodGet, exportCSV, c.address))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}

func Test_server_exportCut(t *testing.T) {
	cases := []struct {
		name       string
		rows       [][]any
		wantStatus int
		wantBody   string
		cut        bool
	}{
		{name: "a failure before any byte", wantStatus: http.StatusInternalServerError,
			wantBody: `{"code":"internal"}`},
		{name: "a failure after the first bytes", rows: slices.Repeat([][]any{{strings.Repeat("x", 100), 2.5}}, 1000),
			wantStatus: http.StatusOK, cut: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exports := &fakeExports{rows: c.rows, failing: errors.New("read stopped")}
			server := httptest.NewServer(setupExports(t, callerAdmin, exports))
			t.Cleanup(server.Close)
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+exportCSV, nil)
			require.NoError(t, err)

			resp, err := server.Client().Do(req)
			require.NoError(t, err)
			t.Cleanup(func() { assert.NoError(t, resp.Body.Close()) })
			body, readErr := io.ReadAll(resp.Body)

			assert.Equal(t, c.wantStatus, resp.StatusCode)
			if c.cut {
				assert.Error(t, readErr)
				return
			}
			require.NoError(t, readErr)
			assert.JSONEq(t, c.wantBody, string(body))
		})
	}
}
