package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
)

var errRequestOver = errors.New("who sends the request was not asked before it ended")

type callerKey struct{}

// callerMemo asks the sign-in who sends one request, at most once and only while it is served, as
// the answer may renew the session on its response.
type callerMemo struct {
	mu    sync.Mutex
	ask   func() auth.Caller // nil once the request is over
	known *auth.Caller
}

// caller fails when the provider cannot say who sends the request.
func (m *callerMemo) caller() (auth.Caller, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.known == nil {
		if m.ask == nil {
			return auth.Caller{Kind: auth.Unavailable}, errRequestOver
		}
		asked := m.ask()
		m.known = &asked
	}
	if m.known.Kind == auth.Unavailable {
		return *m.known, errSignInUnavailable
	}
	return *m.known, nil
}

func (m *callerMemo) who() (rules.Who, error) {
	caller, err := m.caller()
	if err != nil {
		return rules.Who{}, err
	}
	return rightsOf(caller), nil
}

// end waits for a question under way, after which the response is not written to any more.
func (m *callerMemo) end() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ask = nil
}

// withCaller lets whoever holds the context of a request know who sends it. The question outlives
// a client that left, which would otherwise pass for a visitor.
func (s *server) withCaller(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		memo := &callerMemo{ask: func() auth.Caller {
			return s.signIn.Caller(w, r.WithContext(context.WithoutCancel(r.Context())))
		}}
		defer memo.end()
		ctx := rules.WithVisitor(rules.WithResolver(r.Context(), memo.who), s.limits.Visitor(r))
		ctx = context.WithValue(ctx, callerKey{}, memo)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// identify resolves who sends a request; a session the provider cannot be asked about is a failure.
func identify(r *http.Request) (auth.Caller, error) {
	memo, ok := r.Context().Value(callerKey{}).(*callerMemo)
	if !ok {
		return auth.Caller{Kind: auth.Unavailable}, errors.New("the request carries no caller")
	}
	return memo.caller()
}

// refusal is why the caller may not use an access needing a session, nil when they may.
func refusal(caller auth.Caller, access Access) error {
	switch {
	case caller.Kind != auth.SignedIn:
		return errUnauthenticated
	case access == AccessAdmin && !caller.Administrator:
		return errForbidden
	default:
		return nil
	}
}

func rightsOf(caller auth.Caller) rules.Who {
	return rules.Who{ID: caller.ID, Administrator: caller.Administrator, Roles: slices.Clone(caller.Roles)}
}

// signedIn serves a write to who is signed in, what they may write being the storage's to tell.
func (s *server) signedIn(handle func(http.ResponseWriter, *http.Request, rules.Who)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, err := identify(r)
		if err == nil {
			err = refusal(caller, AccessRules)
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		handle(w, r, rightsOf(caller))
	}
}
