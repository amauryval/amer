package auth

import (
	"net/http"

	"github.com/amauryval/goauth/types"
)

// whenLive answers 503 until the provider answered.
func whenLive(live *liveProvider, serve func(*openProvider, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		opened := live.Load()
		if opened == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		serve(opened, w, r)
	}
}

func (s *SignIn) providerHandlers(live *liveProvider) Handlers {
	return Handlers{
		Config:  serverFlowConfig,
		Session: whenLive(live, serveProviderSession),
		Login: whenLive(live, func(p *openProvider, w http.ResponseWriter, r *http.Request) {
			s.keepReturn(w, r)
			p.flow.LoginHandler()(w, r)
		}),
		Callback: whenLive(live, func(p *openProvider, w http.ResponseWriter, r *http.Request) {
			s.forgetCarriedReturn(w, r)
			p.flow.CallbackHandler()(w, r)
		}),
		Logout: s.logout(live),
	}
}

// serveProviderSession describes the signed in by the profile the provider holds, which a failure
// to read only leaves out.
func serveProviderSession(p *openProvider, w http.ResponseWriter, r *http.Request) {
	session, token, err := p.verify(w, r)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if session.LoggedIn && session.User != nil {
		session.Profile = profileOf(p, r, token, session.User)
	}
	writeSession(w, session)
}

func profileOf(p *openProvider, r *http.Request, token string, user *types.UserInfo) *types.Profile {
	profile, err := p.verifier.Profile(r.Context(), token, user.ID)
	if err != nil {
		return nil
	}
	return profile
}

func (s *SignIn) logout(live *liveProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		opened := live.Load()
		if opened == nil {
			s.dropSession(w, r)
			return
		}
		opened.flow.LogoutHandler()(&signOutWriter{ResponseWriter: w, signIn: s, request: r}, r)
	}
}

// dropSession signs the browser out here alone, the provider being out of reach.
func (s *SignIn) dropSession(w http.ResponseWriter, r *http.Request) {
	for _, name := range []string{sessionCookie, pendingCookie} {
		http.SetCookie(w, &http.Cookie{Name: name, Path: "/", MaxAge: -1, HttpOnly: true,
			Secure: s.secureCookies, SameSite: http.SameSiteLaxMode})
	}
	s.forgetCarriedReturn(w, r)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, requestedPath(r, s.admin), http.StatusFound)
}

// signOutWriter brings the browser back where it asked when the provider has no logout of its own,
// and keeps that place while the provider does its own.
type signOutWriter struct {
	http.ResponseWriter
	signIn  *SignIn
	request *http.Request
}

func (w *signOutWriter) WriteHeader(status int) {
	switch status {
	case http.StatusNoContent:
		w.signIn.forgetCarriedReturn(w.ResponseWriter, w.request)
		w.Header().Set("Location", requestedPath(w.request, w.signIn.admin))
		status = http.StatusFound
	case http.StatusFound:
		w.signIn.keepReturn(w.ResponseWriter, w.request)
	}
	w.ResponseWriter.WriteHeader(status)
}
