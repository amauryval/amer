package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	measureTarget = "/api/geometry/measure"
	measurePoint  = `{"type":"Point","coordinates":[2.35,48.85]}`
	measureBody   = `{"srid":2154,"geometry":` + measurePoint + `}`
)

func floatOf(value float64) *float64 { return &value }

func Test_server_measure(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		measureErr error
		wantStatus int
		wantBody   string
	}{
		{name: "signed out", caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "not an administrator", caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "an unknown projection", caller: callerAdmin, measureErr: &tiles.UnknownProjectionError{SRID: 1234},
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"unknown_srid","params":{"srid":1234}}`},
		{name: "the tiles unavailable", caller: callerAdmin, measureErr: tiles.ErrUnavailable,
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			maker := &fakeTileMaker{measureErr: c.measureErr}
			handler := setupTileAPI(t, &fakeSignIn{caller: c.caller}, &fakeTileSources{}, maker)

			rec := serve(handler, setupRequest(t, http.MethodPost, measureTarget, measureBody, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_measure_answer(t *testing.T) {
	cases := []struct {
		name     string
		measures schema.Measures
		wantBody string
	}{
		{name: "a polygon", measures: schema.Measures{Area: floatOf(5120.4), Perimeter: floatOf(310.2)},
			wantBody: `{"length":null,"area":5120.4,"perimeter":310.2,"position":null}`},
		{name: "a line", measures: schema.Measures{Length: floatOf(1000)},
			wantBody: `{"length":1000,"area":null,"perimeter":null,"position":null}`},
		{name: "a point", measures: schema.Measures{Position: &[2]float64{2.35, 48.85}},
			wantBody: `{"length":null,"area":null,"perimeter":null,"position":[2.35,48.85]}`},
		{name: "nothing of the kind", wantBody: `{"length":null,"area":null,"perimeter":null,"position":null}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			maker := &fakeTileMaker{measures: c.measures}
			handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, &fakeTileSources{}, maker)

			rec := serve(handler, setupRequest(t, http.MethodPost, measureTarget, measureBody, nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_measure_passes(t *testing.T) {
	maker := &fakeTileMaker{}
	handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, &fakeTileSources{}, maker)

	rec := serve(handler, setupRequest(t, http.MethodPost, measureTarget, measureBody, nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 2154, maker.srid)
	assert.Equal(t, measurePoint, maker.geometry)
}

func Test_server_measure_invalid(t *testing.T) {
	wrongGeometry := problemsBody(`{"path":"geometry","code":"type","params":{"type":"geometry"}}`)
	wrongInteger := problemsBody(`{"path":"srid","code":"type","params":{"type":"integer"}}`)
	cases := []struct {
		name     string
		body     string
		wantBody string
	}{
		{name: "geometry missing", body: `{"srid":2154}`,
			wantBody: problemsBody(`{"path":"geometry","code":"required"}`)},
		{name: "geometry null", body: `{"srid":2154,"geometry":null}`, wantBody: wrongGeometry},
		{name: "a malformed geometry", body: `{"srid":2154,"geometry":{"type":"LineString","coordinates":[[0,0]]}}`,
			wantBody: wrongGeometry},
		{name: "a collection in a collection",
			body:     `{"srid":2154,"geometry":{"type":"GeometryCollection","geometries":[{"type":"GeometryCollection","geometries":[]}]}}`,
			wantBody: wrongGeometry},
		{name: "srid missing", body: `{"geometry":` + measurePoint + `}`,
			wantBody: problemsBody(`{"path":"srid","code":"required"}`)},
		{name: "srid under 1", body: `{"srid":0,"geometry":` + measurePoint + `}`,
			wantBody: problemsBody(`{"path":"srid","code":"min","params":{"min":1}}`)},
		{name: "srid fractional", body: `{"srid":1.5,"geometry":` + measurePoint + `}`, wantBody: wrongInteger},
		{name: "srid text", body: `{"srid":"2154","geometry":` + measurePoint + `}`, wantBody: wrongInteger},
		{name: "an unknown key", body: `{"srid":2154,"geometry":` + measurePoint + `,"unknown":1}`,
			wantBody: problemsBody(`{"path":"unknown","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, &fakeTileSources{}, &fakeTileMaker{})

			rec := serve(handler, setupRequest(t, http.MethodPost, measureTarget, c.body, nil))

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}
