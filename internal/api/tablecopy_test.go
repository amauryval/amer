package api

import (
	"context"
	"net/http"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tablecopy"
)

const (
	tableCheckTarget = "/api/files/a/table/check"
	tableCopyTarget  = "/api/files/a/table"
	tableFieldsJSON  = `[{"column":"code","name":"code","type":"text","required":true,"unique":true}]`
	tableBody        = `{"version":1,"name":"items","fields":` + tableFieldsJSON + `}`
	tableLeavingOut  = `{"version":1,"name":"items","fields":` + tableFieldsJSON + `,"leave_out":true}`
	reportBody       = `{"rows":3,"refused":0,"reasons":[],"shapes":{"geom":{"point":2}}}`
	startedBody      = `{"version":1,"table":"items"}`
)

var tableTargets = []string{tableCheckTarget, tableCopyTarget}

type fakeTableCopies struct {
	report  tablecopy.Report
	started tablecopy.Started
	err     error
	src     datafile.Source
	req     tablecopy.Request
}

func (f *fakeTableCopies) Check(_ context.Context, src datafile.Source, req tablecopy.Request) (tablecopy.Report, error) {
	f.src, f.req = src, req
	return f.report, f.err
}

func (f *fakeTableCopies) Copy(_ context.Context, src datafile.Source, req tablecopy.Request) (tablecopy.Started, error) {
	f.src, f.req = src, req
	return f.started, f.err
}

func setupTableCopyAPI(t *testing.T, caller auth.Caller, files *fakeFiles, copies *fakeTableCopies) http.Handler {
	t.Helper()
	handler, _, _ := setupFileAPI(t, Config{SignIn: &fakeSignIn{caller: caller}, Files: files, TableCopies: copies})
	return handler
}

func Test_server_tableCopyAccess(t *testing.T) {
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
		for _, target := range tableTargets {
			t.Run(c.name+" "+target, func(t *testing.T) {
				handler := setupTableCopyAPI(t, c.caller, &fakeFiles{found: setupFoundFile(false)}, &fakeTableCopies{})

				rec := serve(handler, setupRequest(t, http.MethodPost, target, tableBody, nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			})
		}
	}
}

func Test_server_tableCopyBody(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantBody string
	}{
		{name: "no version", body: `{"name":"items","fields":[]}`,
			wantBody: problemsBody(`{"path":"version","code":"required"}`)},
		{name: "no name", body: `{"version":1,"fields":[]}`,
			wantBody: problemsBody(`{"path":"name","code":"required"}`)},
		{name: "no fields", body: `{"version":1,"name":"items"}`,
			wantBody: problemsBody(`{"path":"fields","code":"required"}`)},
		{name: "a version not a whole number", body: `{"version":"1","name":"items","fields":[]}`,
			wantBody: problemsBody(`{"path":"version","code":"type","params":{"type":"integer"}}`)},
		{name: "a name not a text", body: `{"version":1,"name":5,"fields":[]}`,
			wantBody: problemsBody(`{"path":"name","code":"type","params":{"type":"string"}}`)},
		{name: "an unknown key", body: `{"version":1,"name":"items","fields":[],"x":1}`,
			wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
	}
	for _, c := range cases {
		for _, target := range tableTargets {
			t.Run(c.name+" "+target, func(t *testing.T) {
				handler := setupTableCopyAPI(t, callerAdmin, &fakeFiles{found: setupFoundFile(false)}, &fakeTableCopies{})

				rec := serve(handler, setupRequest(t, http.MethodPost, target, c.body, nil))

				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			})
		}
	}
}

func Test_server_checkTableCopy(t *testing.T) {
	report := tablecopy.Report{Rows: 3, Reasons: []tablecopy.Reason{},
		Shapes: map[string]map[schema.Shape]int64{"geom": {"point": 2}}}
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "a report", body: tableBody, wantStatus: http.StatusOK, wantBody: reportBody},
		{name: "leave_out refused", body: tableLeavingOut, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"leave_out","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupTableCopyAPI(t, callerAdmin, &fakeFiles{found: setupFoundFile(false)},
				&fakeTableCopies{report: report})

			rec := serve(handler, setupRequest(t, http.MethodPost, tableCheckTarget, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_copyTable(t *testing.T) {
	handler := setupTableCopyAPI(t, callerAdmin, &fakeFiles{found: setupFoundFile(false)},
		&fakeTableCopies{started: tablecopy.Started{Version: 1, Table: "items"}})

	rec := serve(handler, setupRequest(t, http.MethodPost, tableCopyTarget, tableBody, nil))

	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.JSONEq(t, startedBody, rec.Body.String())
}

func Test_server_tableCopy_reaches(t *testing.T) {
	wanted := tablecopy.Request{Version: 1, Name: "items",
		Fields: []tablecopy.Field{{Column: "code", Name: "code", Type: schema.Text, Required: true, Unique: true}}}
	cases := []struct {
		name     string
		target   string
		body     string
		leaveOut bool
	}{
		{name: "a check", target: tableCheckTarget, body: tableBody},
		{name: "a copy", target: tableCopyTarget, body: tableBody},
		{name: "a copy leaving out", target: tableCopyTarget, body: tableLeavingOut, leaveOut: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			copies := &fakeTableCopies{}
			handler := setupTableCopyAPI(t, callerAdmin, &fakeFiles{found: setupFoundFile(false)}, copies)
			want := wanted
			want.LeaveOut = c.leaveOut

			serve(handler, setupRequest(t, http.MethodPost, c.target, c.body, nil))

			assert.Equal(t, datafile.Source{Content: "c", Digest: "d", Type: "text/csv",
				Corrections: map[string]schema.Type{"code": schema.Text}}, copies.src)
			assert.Equal(t, want, copies.req)
		})
	}
}

func Test_server_tableCopyFailures(t *testing.T) {
	cases := []struct {
		name       string
		findErr    error
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "an unknown file", findErr: store.ErrNotFound, wantStatus: http.StatusNotFound,
			wantBody: `{"code":"not_found"}`},
		{name: "rows refused", err: &tablecopy.RefusedError{Rows: 2}, wantStatus: http.StatusUnprocessableEntity,
			wantBody: `{"code":"refused_rows","params":{"rows":2}}`},
		{name: "a run under way", err: jobs.ErrRunning, wantStatus: http.StatusConflict,
			wantBody: `{"code":"running"}`},
		{name: "a schema changed meanwhile", err: &store.SchemaConflictError{Current: 5}, wantStatus: http.StatusConflict,
			wantBody: `{"code":"conflict","params":{"version":5}}`},
		{name: "a full disk", err: syscall.ENOSPC, wantStatus: http.StatusInsufficientStorage,
			wantBody: `{"code":"disk_full"}`},
		{name: "a file of another format", err: &datafile.Failure{Code: datafile.CodeUnreadable,
			Params: map[string]any{"reason": "format"}}, wantStatus: http.StatusUnprocessableEntity,
			wantBody: `{"code":"unreadable_data","params":{"reason":"format"}}`},
	}
	for _, c := range cases {
		for _, target := range tableTargets {
			t.Run(c.name+" "+target, func(t *testing.T) {
				files := &fakeFiles{found: setupFoundFile(false), findErr: c.findErr}
				handler := setupTableCopyAPI(t, callerAdmin, files, &fakeTableCopies{err: c.err})

				rec := serve(handler, setupRequest(t, http.MethodPost, target, tableBody, nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			})
		}
	}
}
