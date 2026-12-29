package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/store"
)

const diagramDocument = `{"cards":{"a":{"x":0,"y":100000}}}`

type fakeDiagram struct {
	kept   map[string]store.Place
	places map[string]store.Place
}

func (d *fakeDiagram) ReadDiagram(context.Context) (map[string]store.Place, error) {
	return d.kept, nil
}

func (d *fakeDiagram) WriteDiagram(_ context.Context, places map[string]store.Place) (map[string]store.Place, error) {
	d.places = places
	return d.kept, nil
}

type memoryDiagram struct{ kept map[string]store.Place }

func (m *memoryDiagram) ReadDiagram(context.Context) (map[string]store.Place, error) {
	return m.kept, nil
}

func (m *memoryDiagram) WriteDiagram(_ context.Context, places map[string]store.Place) (map[string]store.Place, error) {
	m.kept = places
	return places, nil
}

func setupDiagramAPI(t *testing.T, signIn SignIn, diagram Diagram) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: signIn, Diagram: diagram})
	return handler
}

func Test_server_diagram(t *testing.T) {
	one := map[string]store.Place{"a": {X: 0, Y: 100000}}
	none := map[string]store.Place{}
	cases := []struct {
		name       string
		method     string
		query      string
		body       string
		caller     auth.Caller
		kept       map[string]store.Place
		wantStatus int
		wantBody   string
		wantAllow  string
		wantPlaces map[string]store.Place
	}{
		{name: "the empty diagram read", method: http.MethodGet, caller: callerAdmin, kept: none,
			wantStatus: http.StatusOK, wantBody: `{"cards":{}}`},
		{name: "the places read", method: http.MethodGet, caller: callerAdmin, kept: one,
			wantStatus: http.StatusOK, wantBody: diagramDocument},
		{name: "the places written and answered", method: http.MethodPut, body: diagramDocument, caller: callerAdmin, kept: one,
			wantStatus: http.StatusOK, wantBody: diagramDocument, wantPlaces: one},
		{name: "an empty write lets the administration place the cards", method: http.MethodPut, body: `{"cards":{}}`, caller: callerAdmin, kept: none,
			wantStatus: http.StatusOK, wantBody: `{"cards":{}}`, wantPlaces: none},
		{name: "a visitor reads", method: http.MethodGet, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a visitor writes", method: http.MethodPut, body: diagramDocument, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a user who is not an administrator reads", method: http.MethodGet, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a user who is not an administrator writes", method: http.MethodPut, body: diagramDocument, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a POST is refused", method: http.MethodPost, body: `{"cards":{}}`, caller: callerAdmin,
			wantStatus: http.StatusMethodNotAllowed, wantBody: `{"code":"method_not_allowed"}`, wantAllow: "GET, HEAD, PUT"},
		{name: "a query parameter is refused", method: http.MethodPut, query: "?x=1", body: diagramDocument, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"x","code":"unknown"}]}}`},
		{name: "cards missing", method: http.MethodPut, body: `{}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards","code":"required"}]}}`},
		{name: "cards not an object", method: http.MethodPut, body: `{"cards":[]}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards","code":"type","params":{"type":"object"}}]}}`},
		{name: "a card null", method: http.MethodPut, body: `{"cards":{"a":null}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a","code":"type","params":{"type":"object"}}]}}`},
		{name: "a card not an object", method: http.MethodPut, body: `{"cards":{"a":1}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a","code":"type","params":{"type":"object"}}]}}`},
		{name: "an unknown top key", method: http.MethodPut, body: `{"cards":{},"z":1}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"z","code":"unknown"}]}}`},
		{name: "an unknown key in a card", method: http.MethodPut, body: `{"cards":{"a":{"x":0,"y":0,"z":1}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.z","code":"unknown"}]}}`},
		{name: "x missing", method: http.MethodPut, body: `{"cards":{"a":{"y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"required"}]}}`},
		{name: "x a decimal", method: http.MethodPut, body: `{"cards":{"a":{"x":1.5,"y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"type","params":{"type":"integer"}}]}}`},
		{name: "x in exponent form", method: http.MethodPut, body: `{"cards":{"a":{"x":1e3,"y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"type","params":{"type":"integer"}}]}}`},
		{name: "x a string", method: http.MethodPut, body: `{"cards":{"a":{"x":"1","y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"type","params":{"type":"integer"}}]}}`},
		{name: "x null", method: http.MethodPut, body: `{"cards":{"a":{"x":null,"y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"type","params":{"type":"integer"}}]}}`},
		{name: "x below zero", method: http.MethodPut, body: `{"cards":{"a":{"x":-1,"y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"min","params":{"min":0}}]}}`},
		{name: "x above the maximum", method: http.MethodPut, body: `{"cards":{"a":{"x":100001,"y":0}}}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"max","params":{"max":100000}}]}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeDiagram{kept: c.kept}
			handler := setupDiagramAPI(t, &fakeSignIn{caller: c.caller}, fake)

			rec := serve(handler, setupRequest(t, c.method, "/api/diagram"+c.query, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, c.wantPlaces, fake.places)
			if c.wantAllow != "" {
				assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
			}
		})
	}
}

func Test_server_diagram_keeper(t *testing.T) {
	storage := &memoryDiagram{kept: map[string]store.Place{}}
	handler := setupDiagramAPI(t, &fakeSignIn{caller: callerAdmin}, storage)

	written := serve(handler, setupRequest(t, http.MethodPut, "/api/diagram", diagramDocument, nil))
	require.Equal(t, http.StatusOK, written.Code)

	refused := serve(handler, setupRequest(t, http.MethodPut, "/api/diagram", `{"cards":{"a":{"x":1.5,"y":0}}}`, nil))

	assert.Equal(t, http.StatusBadRequest, refused.Code)
	assert.JSONEq(t, `{"code":"invalid","params":{"problems":[{"path":"cards.a.x","code":"type","params":{"type":"integer"}}]}}`, refused.Body.String())

	read := serve(handler, setupRequest(t, http.MethodGet, "/api/diagram", "", nil))

	assert.Equal(t, http.StatusOK, read.Code)
	assert.JSONEq(t, diagramDocument, read.Body.String())
}
