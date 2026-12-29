package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/store"
)

type fakeRecords struct {
	err    error
	calls  int
	table  string
	id     string
	who    rules.Who
	params url.Values
}

func (r *fakeRecords) List(_ context.Context, table string, who rules.Who, params url.Values) (store.Page, error) {
	r.calls++
	r.table, r.who, r.params = table, who, params
	return store.Page{Items: []store.Record{}}, r.err
}

func (r *fakeRecords) Find(_ context.Context, table, id string, who rules.Who, params url.Values) (store.Item, error) {
	r.calls++
	r.table, r.id, r.who, r.params = table, id, who, params
	return store.Item{Item: store.Record{"id": id}}, r.err
}

func Test_server_records_caller(t *testing.T) {
	const (
		unauthenticated = `{"code":"unauthenticated"}`
		forbidden       = `{"code":"forbidden"}`
		unavailable     = `{"code":"unavailable"}`
	)
	cases := []struct {
		name       string
		caller     auth.Caller
		query      string
		wantStatus int
		wantBody   string
		wantAdmin  bool
		wantRoles  []string
	}{
		{name: "administrator", caller: callerAdmin, wantStatus: http.StatusOK, wantAdmin: true, wantRoles: []string{"admin"}},
		{name: "administrator, as the administrator", caller: callerAdmin, query: "?as=admin", wantStatus: http.StatusOK, wantAdmin: true, wantRoles: []string{"admin"}},
		{name: "administrator, as the user", caller: callerAdmin, query: "?as=user", wantStatus: http.StatusOK, wantAdmin: true, wantRoles: []string{"admin"}},
		{name: "administrator, as a visitor", caller: callerAdmin, query: "?as=visitor", wantStatus: http.StatusOK},
		{name: "visitor", caller: callerVisitor, wantStatus: http.StatusOK},
		{name: "visitor, as a visitor", caller: callerVisitor, query: "?as=visitor", wantStatus: http.StatusOK},
		{name: "visitor, as the user", caller: callerVisitor, query: "?as=user", wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "visitor, as the administrator", caller: callerVisitor, query: "?as=admin", wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "visitor, as both", caller: callerVisitor, query: "?as=visitor&as=admin", wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "stranger", caller: callerStranger, wantStatus: http.StatusOK},
		{name: "stranger, as the user", caller: callerStranger, query: "?as=user", wantStatus: http.StatusOK},
		{name: "stranger, as the administrator", caller: callerStranger, query: "?as=admin", wantStatus: http.StatusForbidden, wantBody: forbidden},
		{name: "editor", caller: callerEditor, wantStatus: http.StatusOK, wantRoles: []string{"editor"}},
		{name: "unavailable provider", caller: callerUnavailable, wantStatus: http.StatusServiceUnavailable, wantBody: unavailable},
		{name: "unavailable provider, as a visitor", caller: callerUnavailable, query: "?as=visitor", wantStatus: http.StatusOK},
		{name: "unavailable provider, as the user", caller: callerUnavailable, query: "?as=user", wantStatus: http.StatusServiceUnavailable, wantBody: unavailable},
		{name: "unavailable provider, as the administrator", caller: callerUnavailable, query: "?as=admin", wantStatus: http.StatusServiceUnavailable, wantBody: unavailable},
	}
	routes := []struct {
		name   string
		target string
		wantID string
		want   string
	}{
		{name: "list", target: "/api/table/items", want: `{"items":[],"next":null}`},
		{name: "find", target: "/api/table/items/a", wantID: "a", want: `{"item":{"id":"a"}}`},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.name+" "+c.name, func(t *testing.T) {
				records := &fakeRecords{}
				handler, _ := setupAPI(t, Config{Records: records, SignIn: &fakeSignIn{caller: c.caller}})

				rec := serve(handler, setupRequest(t, http.MethodGet, route.target+c.query, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
				if c.wantBody != "" {
					assert.JSONEq(t, c.wantBody, rec.Body.String())
					assert.Zero(t, records.calls)
					return
				}
				assert.JSONEq(t, route.want, rec.Body.String())
				assert.Equal(t, "items", records.table)
				assert.Equal(t, route.wantID, records.id)
				assert.Equal(t, rules.Who{Administrator: c.wantAdmin, Roles: c.wantRoles}, records.who)
			})
		}
	}
}

func Test_server_records_query(t *testing.T) {
	cases := []struct {
		name       string
		query      string
		err        error
		wantStatus int
		wantBody   string
		wantParams url.Values
	}{
		{name: "the parameters are handed over", query: "?filter[n][in]=1&filter[n][in]=2&sort=-n", wantStatus: http.StatusOK,
			wantBody: `{"items":[],"next":null}`, wantParams: url.Values{"filter[n][in]": {"1", "2"}, "sort": {"-n"}}},
		{name: "a query that cannot be read whole", query: "?limit=1;filter[n]=1", wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"query","code":"unknown"}]}}`},
		{name: "a table that does not exist for the caller", err: store.ErrNotFound, wantStatus: http.StatusNotFound,
			wantBody: `{"code":"not_found"}`, wantParams: url.Values{}},
		{name: "an unexpected error hides its cause", err: errors.New("disk on fire"), wantStatus: http.StatusInternalServerError,
			wantBody: `{"code":"internal"}`, wantParams: url.Values{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			records := &fakeRecords{err: c.err}
			handler, _ := setupAPI(t, Config{Records: records})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/table/items"+c.query, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, c.wantParams, records.params)
		})
	}
}
