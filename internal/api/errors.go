package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"syscall"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/export"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tablecopy"
	"github.com/amauryval/amer/internal/tiles"
	"github.com/amauryval/amer/internal/versions"
)

const (
	codeInvalid          = "invalid"
	codeUnauthenticated  = "unauthenticated"
	codeForbidden        = "forbidden"
	codeHostRefused      = "host_refused"
	codeOriginRefused    = "origin_refused"
	codeNotFound         = "not_found"
	codeMethodNotAllowed = "method_not_allowed"
	codeConflict         = "conflict"
	codeUnsupported      = "unsupported"
	codeInUse            = "in_use"
	codeComponentTable   = "component_table"
	codeReferenced       = "referenced"
	codeRunning          = "running"
	codeNotRunning       = "not_running"
	codePinned           = "pinned"
	codeTooLarge         = "too_large"
	codeInternal         = "internal"
	codeUnavailable      = "unavailable"
	codeTooManyRequests  = "too_many_requests"
	codeDiskFull         = "disk_full"
	codeNotWritable      = "not_writable"
	codeServed           = "served"
	codeUnknownSRID      = "unknown_srid"
)

var (
	errUnauthenticated   = errors.New("sign in first")
	errForbidden         = errors.New("not the administrator")
	errSignInUnavailable = errors.New("the sign-in provider cannot be asked")
	errHostRefused       = errors.New("host refused")
	errOriginRefused     = errors.New("cross-origin request refused")
	errMethodNotAllowed  = errors.New("method not allowed")
	errTooManyRequests   = errors.New("too many requests from this address")
)

// Problem is the body of a failure.
type Problem struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
	Write  *int           `json:"write,omitempty"` // the rank of the write of a batch that failed
}

// problemOf is the answer to a failure; in a batch it names the write, unless its problems do.
func problemOf(err error) (int, Problem) {
	status, problem := answerOf(err)
	var failed *store.WriteError
	if errors.As(err, &failed) && problem.Params["problems"] == nil {
		problem.Write = &failed.Index
	}
	return status, problem
}

// conflictOfSchema is the answer to a change of the schema that cannot be made as asked, if err is one.
func conflictOfSchema(err error) (Problem, bool) {
	var stale *store.SchemaConflictError
	var unsupported *schema.UnsupportedError
	var inUse *store.InUseError
	var component *schema.ComponentTableError
	var served *schema.ServedError
	switch {
	case errors.As(err, &stale):
		return Problem{Code: codeConflict, Params: map[string]any{"version": stale.Current}}, true
	case errors.As(err, &unsupported):
		return Problem{Code: codeUnsupported,
			Params: map[string]any{keyTable: unsupported.Table, "field": unsupported.Field}}, true
	case errors.As(err, &inUse):
		return Problem{Code: codeInUse, Params: map[string]any{keyTable: inUse.Table}}, true
	case errors.As(err, &component):
		return Problem{Code: codeComponentTable, Params: map[string]any{keyTable: component.Table}}, true
	case errors.As(err, &served):
		return servedProblem(served), true
	default:
		return Problem{}, false
	}
}

// servedProblem names the field only when one is served, the table otherwise.
func servedProblem(served *schema.ServedError) Problem {
	params := map[string]any{keyTable: served.Table, "versions": served.Versions}
	if served.Field != "" {
		params["field"] = served.Field
	}
	return Problem{Code: codeServed, Params: params}
}

// conflictOfState is the answer to what cannot be done in the present state, if err is one.
func conflictOfState(err error) (Problem, bool) {
	switch {
	case errors.Is(err, jobs.ErrRunning):
		return Problem{Code: codeRunning}, true
	case errors.Is(err, jobs.ErrNotRunning):
		return Problem{Code: codeNotRunning}, true
	case errors.Is(err, store.ErrNotWritable):
		return Problem{Code: codeNotWritable}, true
	case errors.Is(err, archives.ErrPinned):
		return Problem{Code: codePinned}, true
	default:
		return conflictOfSchema(err)
	}
}

// unprocessable is the answer to what is understood and cannot be done, if err is one.
func unprocessable(err error) (Problem, bool) {
	var refusal *store.Refusal
	var projection *tiles.UnknownProjectionError
	var data *datafile.Failure
	var refused *tablecopy.RefusedError
	switch {
	case errors.As(err, &refused):
		return Problem{Code: tablecopy.CodeRefusedRows, Params: map[string]any{"rows": refused.Rows}}, true
	case errors.As(err, &data):
		return Problem{Code: data.Code, Params: data.Params}, true
	case errors.As(err, &refusal):
		return Problem{Code: refusal.Code, Params: refusal.Params}, true
	case errors.As(err, &projection):
		return Problem{Code: codeUnknownSRID, Params: map[string]any{"srid": projection.SRID}}, true
	default:
		return Problem{}, false
	}
}

func answerOf(err error) (int, Problem) {
	var notAllowed *versions.NotAllowedError
	if errors.As(err, &notAllowed) {
		return http.StatusMethodNotAllowed, Problem{Code: codeMethodNotAllowed}
	}
	if problem, ok := conflictOfState(err); ok {
		return http.StatusConflict, problem
	}
	if problem, ok := unprocessable(err); ok {
		return http.StatusUnprocessableEntity, problem
	}
	var conflict *store.ConflictError
	var invalid *store.InvalidError
	var referenced *store.ReferencedError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &conflict):
		return http.StatusConflict, Problem{Code: codeConflict, Params: map[string]any{"current": conflict.Current}}
	case errors.As(err, &invalid):
		return http.StatusBadRequest, Problem{Code: codeInvalid, Params: map[string]any{"problems": invalid.Problems}}
	case errors.As(err, &referenced):
		return http.StatusConflict, Problem{Code: codeReferenced,
			Params: map[string]any{keyTable: referenced.Table, "field": referenced.Field}}
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge, Problem{Code: codeTooLarge}
	case errors.Is(err, disk.ErrFull), errors.Is(err, syscall.ENOSPC):
		return http.StatusInsufficientStorage, Problem{Code: codeDiskFull}
	case errors.Is(err, errTooManyRequests):
		return http.StatusTooManyRequests, Problem{Code: codeTooManyRequests}
	case errors.Is(err, store.ErrClosed), errors.Is(err, errSignInUnavailable), errors.Is(err, realtime.ErrStopped),
		errors.Is(err, tiles.ErrUnavailable), errors.Is(err, datafile.ErrUnavailable),
		errors.Is(err, export.ErrUnavailable):
		return http.StatusServiceUnavailable, Problem{Code: codeUnavailable}
	case errors.Is(err, errUnauthenticated):
		return http.StatusUnauthorized, Problem{Code: codeUnauthenticated}
	case errors.Is(err, errForbidden), errors.Is(err, store.ErrForbidden):
		return http.StatusForbidden, Problem{Code: codeForbidden}
	case errors.Is(err, files.ErrContent), errors.Is(err, store.ErrUnknownTable), errors.Is(err, store.ErrConstraint), errors.Is(err, errNotUpgrade):
		return http.StatusBadRequest, Problem{Code: codeInvalid}
	case errors.Is(err, store.ErrNotFound):
		return http.StatusNotFound, Problem{Code: codeNotFound}
	case errors.Is(err, errHostRefused):
		return http.StatusForbidden, Problem{Code: codeHostRefused}
	case errors.Is(err, errOriginRefused):
		return http.StatusForbidden, Problem{Code: codeOriginRefused}
	case errors.Is(err, errMethodNotAllowed):
		return http.StatusMethodNotAllowed, Problem{Code: codeMethodNotAllowed}
	default:
		return http.StatusInternalServerError, Problem{Code: codeInternal}
	}
}

func clientGone(r *http.Request, err error) bool {
	return errors.Is(err, context.Canceled) && r.Context().Err() != nil
}

func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	s.failKept(w, r, err, "no-store")
}

func (s *server) failKept(w http.ResponseWriter, r *http.Request, err error, kept string) {
	if clientGone(r, err) {
		return
	}
	status, problem := problemOf(err)
	var notAllowed *versions.NotAllowedError
	if errors.As(err, &notAllowed) && problem.Write == nil {
		w.Header().Set("Allow", allowedMethods(r, notAllowed.Allows))
	}
	level := slog.LevelDebug
	if status == http.StatusInternalServerError {
		level = slog.LevelError
	}
	s.logFailure(r, level, "request failed", err)
	s.writeKept(w, r, status, problem, kept)
}

func (s *server) logFailure(r *http.Request, level slog.Level, message string, err error, attrs ...any) {
	attrs = append([]any{"method", r.Method, "path", askedPath(r), "error", err}, attrs...)
	s.logger.Log(r.Context(), level, message, attrs...)
}
