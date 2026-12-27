package api

import (
	"net/http"
	"slices"

	"github.com/amauryval/amer/internal/auth"
)

// Access is who may call a route.
type Access string

// The access of a route, as its x-access comment names it.
const (
	AccessAdmin  Access = "admin"
	AccessPublic Access = "public"
)

// SignIn tells who sends a request and serves the sign-in.
type SignIn interface {
	Caller(http.ResponseWriter, *http.Request) auth.Caller
	Handlers() auth.Handlers
	ProviderOrigin() string
}

// guard applies the access of a route before its handler.
func (s *server) guard(route Route) http.HandlerFunc {
	if route.Access == AccessPublic {
		return route.handle
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if route.opened != nil && route.opened(r) {
			route.handle(w, r)
			return
		}
		switch s.signIn.Caller(w, r) {
		case auth.Administrator:
			route.handle(w, r)
		case auth.Visitor:
			s.fail(w, r, errUnauthenticated)
		case auth.Stranger:
			s.fail(w, r, errForbidden)
		default:
			s.fail(w, r, errSignInUnavailable)
		}
	}
}

// publicFunction reports whether the schema opens the function of the request to anyone.
func (s *server) publicFunction(r *http.Request) bool {
	return slices.Contains(s.state.PublicFunctions(), r.PathValue("name"))
}
