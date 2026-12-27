package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/amauryval/amer/internal/store"
)

// Function is a project's function; the error it returns is answered as a failure.
type Function func(http.ResponseWriter, *http.Request) error

// call serves a function of the project, to the administrator, and to anyone when it is public.
//
//	@Summary	Call a function the project adds in Go
//	@Tags		amer
//	@Param		name	path	string	true	"Function name"
//	@Produce	json
//	@Success	200	"what the function answers, streamed if need be"
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	422	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/rpc/{name} [post]
func (s *server) call(w http.ResponseWriter, r *http.Request) {
	fn, ok := s.functions[r.PathValue("name")]
	if !ok {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	answer := &trackedWriter{ResponseWriter: w}
	defer s.recoverFunction(answer, r)
	err := fn(answer, r)
	switch {
	case err == nil:
	case !answer.began:
		s.fail(w, r, err)
	case !clientGone(r, err):
		s.logFailure(r, slog.LevelError, "function failed after its answer began", err)
	}
}

func (s *server) recoverFunction(answer *trackedWriter, r *http.Request) {
	p := recover()
	if p == nil {
		return
	}
	err, ok := p.(error)
	if ok && errors.Is(err, http.ErrAbortHandler) {
		panic(http.ErrAbortHandler)
	}
	s.logFailure(r, slog.LevelError, "function panicked", fmt.Errorf("panic: %v", p), "stack", string(debug.Stack()))
	if answer.began {
		panic(http.ErrAbortHandler)
	}
	s.writeJSON(answer.ResponseWriter, r, http.StatusInternalServerError, Problem{Code: codeInternal})
}
