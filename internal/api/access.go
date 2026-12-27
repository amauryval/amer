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
	AccessRules  Access = "rules" // the rules of the table decide, by caller
)

// SignIn tells who sends a request and serves the sign-in.
type SignIn interface {
	Caller(http.ResponseWriter, *http.Request) auth.Caller
	Handlers() auth.Handlers
	ProviderOrigin() string
}

// guard applies the access of a route before its handler.
func (s *server) guard(route Route) http.HandlerFunc {
	if route.Access == AccessPublic || route.Access == AccessRules {
		return route.handle
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if route.opened != nil && route.opened(r) {
			route.handle(w, r)
			return
		}
		caller, err := s.identify(w, r)
		if err == nil {
			err = refusal(caller, route.Access)
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		route.handle(w, r)
	}
}

// publicFunction reports whether the schema opens the function of the request to anyone.
func (s *server) publicFunction(r *http.Request) bool {
	return slices.Contains(s.state.PublicFunctions(), r.PathValue("name"))
}
