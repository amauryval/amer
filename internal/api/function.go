package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/store"
)

// Function is a project's function; the error it returns is answered as a failure.
type Function func(http.ResponseWriter, *http.Request) error

// call serves a function of the project, to the administrator and to whom the schema opens it.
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
//	@x-access	"rules"
//	@Router		/rpc/{name} [post]
func (s *server) call(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := s.mayCall(w, r, name); err != nil {
		s.fail(w, r, err)
		return
	}
	fn, ok := s.functions[name]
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

// mayCall is why the request may not call the function; a public one asks nobody who sends it.
func (s *server) mayCall(w http.ResponseWriter, r *http.Request, name string) error {
	current, _ := s.schema.Current()
	access := current.Functions[name]
	if access.Public {
		return nil
	}
	caller, err := s.identify(w, r)
	if err != nil || access.Allows(caller.Kind == auth.SignedIn, caller.Roles) {
		return err
	}
	return refusal(caller, AccessAdmin)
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
