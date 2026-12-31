package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/geofile"
	"github.com/amauryval/amer/internal/schema"
)

const (
	layersTarget  = "/api/files/a/layers"
	tableLayered  = `{"version":1,"name":"items","fields":` + tableFieldsJSON + `,"layer":"north"}`
	layersAnswer  = `{"format":"geojson","layers":[{"name":"features","rows":2,"columns":[{"name":"name","type":"text"},{"name":"geometry","type":"geometry"}],"srid":4326}]}`
	layerTypeBody = `{"path":"layer","code":"type","params":{"type":"string"}}`
)

type fakeLayers struct {
	file geofile.File
	src  datafile.Source
}

func (f *fakeLayers) Layers(_ context.Context, src datafile.Source) (geofile.File, error) {
	f.src = src
	return f.file, nil
}

func setupLayersAPI(t *testing.T, caller auth.Caller, layers *fakeLayers, copies *fakeTableCopies) http.Handler {
	t.Helper()
	handler, _, _ := setupFileAPI(t, Config{SignIn: &fakeSignIn{caller: caller}, Files: &fakeFiles{found: setupFoundFile(false)},
		Layers: layers, TableCopies: copies})
	return handler
}

func Test_server_fileLayersAccess(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "a visitor is asked to sign in", caller: callerVisitor, wantStatus: http.StatusUnauthorized,
			wantBody: `{"code":"unauthenticated"}`},
		{name: "a user is forbidden", caller: callerStranger, wantStatus: http.StatusForbidden,
			wantBody: `{"code":"forbidden"}`},
		{name: "an editor is forbidden", caller: callerEditor, wantStatus: http.StatusForbidden,
			wantBody: `{"code":"forbidden"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupLayersAPI(t, c.caller, &fakeLayers{}, &fakeTableCopies{})

			rec := serve(handler, setupRequest(t, http.MethodGet, layersTarget, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileLayers(t *testing.T) {
	srid := 4326
	file := geofile.File{Format: "geojson", Layers: []geofile.Layer{{Name: "features", Rows: 2,
		Columns: []geofile.Column{{Name: "name", Type: schema.Text}, {Name: "geometry", Type: schema.Geometry}}, SRID: &srid}}}
	handler := setupLayersAPI(t, callerAdmin, &fakeLayers{file: file}, &fakeTableCopies{})

	rec := serve(handler, setupRequest(t, http.MethodGet, layersTarget, "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, layersAnswer, rec.Body.String())
}

func Test_server_tableCopyLayer(t *testing.T) {
	for _, target := range tableTargets {
		t.Run(target, func(t *testing.T) {
			copies := &fakeTableCopies{}
			handler := setupLayersAPI(t, callerAdmin, &fakeLayers{}, copies)

			serve(handler, setupRequest(t, http.MethodPost, target, tableLayered, nil))

			assert.Equal(t, "north", copies.src.Layer)
		})
	}
}

func Test_server_tableCopyLayerType(t *testing.T) {
	for _, target := range tableTargets {
		t.Run(target, func(t *testing.T) {
			handler := setupLayersAPI(t, callerAdmin, &fakeLayers{}, &fakeTableCopies{})
			body := `{"version":1,"name":"items","fields":` + tableFieldsJSON + `,"layer":5}`

			rec := serve(handler, setupRequest(t, http.MethodPost, target, body, nil))

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.JSONEq(t, problemsBody(layerTypeBody), rec.Body.String())
		})
	}
}
