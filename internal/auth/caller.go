package auth

import (
	"context"
	"net/http"
	"slices"

	"github.com/amauryval/goauth/types"
)

// Kind is what is known of who sends a request.
type Kind int

// The kinds of caller.
const (
	Visitor     Kind = iota // signed out
	SignedIn                // holds a session
	Unavailable             // the provider cannot be asked
)

// Caller is who a request comes from; only one signed in has an identifier at the provider and
// roles, as the provider names them.
type Caller struct {
	Kind          Kind
	ID            string
	Administrator bool
	Roles         []string
}

// Caller tells who sends the request by its cookie alone. A session renewed meanwhile is written to w.
func (s *SignIn) Caller(w http.ResponseWriter, r *http.Request) Caller {
	caller, _ := s.Session(w, r)
	return caller
}

// Session is Caller with a way to ask again who holds the same session, later and without renewing
// it: an expired one is over. The second is nil unless the caller is signed in.
func (s *SignIn) Session(w http.ResponseWriter, r *http.Request) (Caller, func(context.Context) Caller) {
	w.Header().Add("Vary", "Cookie")
	session, again, err := s.identify(w, r)
	caller := callerOf(session, err)
	if caller.Kind != SignedIn {
		return caller, nil
	}
	return caller, func(ctx context.Context) Caller { return callerOf(again(ctx)) }
}

func callerOf(session types.SessionInfo, err error) Caller {
	switch {
	case err != nil:
		return Caller{Kind: Unavailable}
	case !session.LoggedIn || session.User == nil:
		return Caller{Kind: Visitor}
	}
	return Caller{
		Kind: SignedIn, ID: session.User.ID,
		Administrator: isAdministrator(session), Roles: session.User.Roles,
	}
}

func isAdministrator(session types.SessionInfo) bool {
	return session.LoggedIn && session.Authorized && slices.Contains(session.Roles, types.RoleAdmin)
}

// writeSession answers who is signed in: authorized tells the administrator, roles are those the
// provider names.
func writeSession(w http.ResponseWriter, session types.SessionInfo) {
	session.Authorized, session.Roles = isAdministrator(session), nil
	if session.User != nil {
		for _, name := range session.User.Roles {
			session.Roles = append(session.Roles, types.Role(name))
		}
	}
	w.Header().Add("Vary", "Authorization")
	w.Header().Add("Vary", "Cookie")
	writeJSON(w, session)
}
