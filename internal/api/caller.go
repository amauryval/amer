package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
)

// identify resolves who sends a request; a session the provider cannot be asked about is a failure.
func (s *server) identify(w http.ResponseWriter, r *http.Request) (auth.Caller, error) {
	caller := s.signIn.Caller(w, r)
	if caller.Kind == auth.Unavailable {
		return caller, errSignInUnavailable
	}
	return caller, nil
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
	return rules.Who{Administrator: caller.Administrator, Roles: caller.Roles}
}

// signedIn serves a write to who is signed in, what they may write being the storage's to tell.
func (s *server) signedIn(handle func(http.ResponseWriter, *http.Request, rules.Who)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		caller, err := s.identify(w, r)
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
