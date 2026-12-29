package api

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"slices"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// paramAPIVersion names the version of an API a real time connection goes by.
const paramAPIVersion = "version"

var errNotUpgrade = errors.New("not a WebSocket upgrade")

// Hub keeps the real time connections.
type Hub interface {
	Serve(http.ResponseWriter, *http.Request, realtime.Session) error
	Connections() int
}

// follow opens the real time connection. Its path is outside /api, which swag cannot describe.
func (s *server) follow(w http.ResponseWriter, r *http.Request) {
	release, ok := s.limits.Socket(s.limits.Visitor(r))
	if !ok {
		s.failLimited(w, r, 0)
		return
	}
	defer release()
	session, err := s.opening(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var failed error
	status := holdFailure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		failed = s.hub.Serve(w, r, session)
	}), w, r)
	switch {
	case errors.Is(failed, realtime.ErrStopped):
		s.fail(w, r, failed)
	case status != 0:
		// The library announces the protocol it wanted.
		for _, header := range []string{"Connection", "Upgrade", "Sec-Websocket-Version"} {
			w.Header().Del(header)
		}
		s.fail(w, r, errors.Join(errNotUpgrade, failed))
	case failed != nil:
		s.logFailure(r, slog.LevelDebug, "real time connection failed", failed)
	}
}

// opening checks the request and tells who opens the connection, before the upgrade, so that a
// session renewed meanwhile leaves with its answer.
func (s *server) opening(w http.ResponseWriter, r *http.Request) (realtime.Session, error) {
	// A browser sends no preflight and lets any site open a socket: it is checked as a write is.
	asWrite := r.WithContext(r.Context())
	asWrite.Method = http.MethodPost
	if err := s.origins.Check(asWrite); err != nil {
		return realtime.Session{}, errors.Join(errOriginRefused, err)
	}
	visitor, version, err := followed(r)
	if err != nil {
		return realtime.Session{}, err
	}
	session := realtime.Session{API: apiOf(r)}
	if version != nil {
		session.Version = *version
	}
	asked := version != nil || session.API != ""
	if asked && (version != nil && *version == "" || !s.answersVersion(session.API, session.Version)) {
		return realtime.Session{}, store.ErrNotFound
	}
	if visitor {
		return session, nil
	}
	caller, recheck := s.signIn.Session(w, r.WithContext(context.WithoutCancel(r.Context())))
	switch caller.Kind {
	case auth.Unavailable:
		return realtime.Session{}, errSignInUnavailable
	case auth.Visitor:
		return session, nil
	}
	session.Who, session.Check = rightsOf(caller), checkOf(recheck)
	return session, nil
}

func checkOf(recheck func(context.Context) auth.Caller) func(context.Context) (rules.Who, error) {
	return func(ctx context.Context) (rules.Who, error) {
		caller := recheck(ctx)
		if caller.Kind == auth.Unavailable {
			return rules.Who{}, errSignInUnavailable
		}
		return rightsOf(caller), nil
	}
}

// followed reads the parameters the route takes: as=visitor, and version, nil when not given.
func followed(r *http.Request) (visitor bool, version *string, err error) {
	params, err := queryParams(r)
	if err != nil {
		return false, nil, err
	}
	var problems schema.Problems
	for _, name := range slices.Sorted(maps.Keys(params)) {
		switch values := params[name]; {
		case name != paramAPIVersion && (name != rules.ParamAs || values[0] != rules.AsVisitor):
			problems.Unknown(name)
		case len(values) > 1:
			problems.Add(name, schema.CodeDuplicate, nil)
		}
	}
	if len(problems) > 0 {
		return false, nil, &store.InvalidError{Problems: problems}
	}
	if params.Has(paramAPIVersion) {
		given := params.Get(paramAPIVersion)
		version = &given
	}
	return params.Has(rules.ParamAs), version, nil
}
