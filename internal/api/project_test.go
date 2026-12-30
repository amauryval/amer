package api

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

type fakeProjector struct {
	err    error
	calls  int
	caller string
}

func (p *fakeProjector) Project(_ context.Context, caller string, _ *schema.Projection) error {
	p.calls++
	p.caller = caller
	return p.err
}

type fakeProjectedRecords struct {
	projection *schema.Projection
}

func (r fakeProjectedRecords) List(_ context.Context, _ string, _ rules.Who, _ url.Values) (store.Page, error) {
	return store.Page{Items: []store.Record{}, Projection: r.projection}, nil
}

func (r fakeProjectedRecords) Find(_ context.Context, _ string, id string, _ rules.Who, _ url.Values) (store.Item, error) {
	return store.Item{Item: store.Record{"id": id}, Projection: r.projection}, nil
}

func Test_server_project(t *testing.T) {
	needed := &schema.Projection{SRID: 4326, Needed: true}
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		projection *schema.Projection
		projectErr error
		wantStatus int
		wantBody   string
		wantCalls  int
		wantCaller string
	}{
		{name: "a user's list", target: "/api/table/items", caller: callerUser, projection: needed,
			wantStatus: http.StatusOK, wantCalls: 1, wantCaller: "user 42"},
		{name: "a visitor's list", target: "/api/table/items", caller: callerVisitor, projection: needed,
			wantStatus: http.StatusOK, wantCalls: 1, wantCaller: "address 192.0.2.1"},
		{name: "a user's record", target: "/api/table/items/1", caller: callerUser, projection: needed,
			wantStatus: http.StatusOK, wantCalls: 1, wantCaller: "user 42"},
		{name: "a visitor's record", target: "/api/table/items/1", caller: callerVisitor, projection: needed,
			wantStatus: http.StatusOK, wantCalls: 1, wantCaller: "address 192.0.2.1"},
		{name: "the projection of the field", target: "/api/table/items", caller: callerUser,
			projection: &schema.Projection{SRID: 3857}, wantStatus: http.StatusOK},
		{name: "no projection asked", target: "/api/table/items", caller: callerUser, wantStatus: http.StatusOK},
		{name: "an unknown projection", target: "/api/table/items", caller: callerUser, projection: needed,
			projectErr: &tiles.UnknownProjectionError{SRID: 1234}, wantStatus: http.StatusUnprocessableEntity,
			wantBody: `{"code":"unknown_srid","params":{"srid":1234}}`, wantCalls: 1, wantCaller: "user 42"},
		{name: "the extension missing", target: "/api/table/items", caller: callerUser, projection: needed,
			projectErr: tiles.ErrUnavailable, wantStatus: http.StatusServiceUnavailable,
			wantBody: `{"code":"unavailable"}`, wantCalls: 1, wantCaller: "user 42"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			projector := &fakeProjector{err: c.projectErr}
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller},
				Records: fakeProjectedRecords{projection: c.projection}, Projector: projector})

			rec := serve(handler, requestFrom(t, http.MethodGet, c.target, limitAddress))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
			assert.Equal(t, c.wantCalls, projector.calls)
			assert.Equal(t, c.wantCaller, projector.caller)
		})
	}
}

func Test_server_project_srid_refused(t *testing.T) {
	unknown := problemsBody(`{"path":"srid","code":"unknown"}`)
	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{name: "a POST", method: http.MethodPost, target: "/api/table/items?srid=4326", body: `{}`},
		{name: "a PATCH", method: http.MethodPatch, target: "/api/table/items/1?srid=4326", body: `{}`},
		{name: "the real time", method: http.MethodGet, target: "/ws?srid=4326"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := &fakeHub{}
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: callerAdmin},
				Records: fakeProjectedRecords{}, Writes: &fakeWrites{}, Hub: hub})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.JSONEq(t, unknown, rec.Body.String())
			assert.Equal(t, 0, hub.served)
		})
	}
}
