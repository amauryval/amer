package api

import (
	"net/http"
)

// authConfig tells the browser how to sign in.
//
//	@Summary	How to sign in
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	object	"server_flow, login_path and logout_path, relative to /api"
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/config [get]
func (s *server) authConfig(w http.ResponseWriter, r *http.Request) {
	s.signIn.Handlers().Config(w, r)
}

// authSession tells who is signed in.
//
//	@Summary	Who is signed in
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	object	"logged_in, authorized, then roles, user and profile when signed in"
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/session [get]
func (s *server) authSession(w http.ResponseWriter, r *http.Request) {
	if serveSignIn(s.signIn.Handlers().Session, w, r) != 0 {
		s.fail(w, r, errSignInUnavailable)
	}
}

// authLogin starts a login.
//
//	@Summary	Start a login
//	@Tags		amer
//	@Param		return_to	query	string	false	"Path of this instance to come back to"
//	@Success	302	"to the provider, or back at once when the sign-in is simulated"
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/login [get]
func (s *server) authLogin(w http.ResponseWriter, r *http.Request) {
	if status := serveSignIn(s.signIn.Handlers().Login, w, r); status != 0 {
		failLogin(w, r, status)
	}
}

// authCallback finishes a login when the provider sends the browser back.
//
//	@Summary	Finish a login
//	@Tags		amer
//	@Success	302	"to where the login was started from, or to the admin with sign_in, the reason of a failure: expired, refused or failed"
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/callback [get]
func (s *server) authCallback(w http.ResponseWriter, r *http.Request) {
	callback := s.signIn.Handlers().Callback
	if callback == nil {
		s.notFound(w, r)
		return
	}
	if status := serveSignIn(callback, w, r); status != 0 {
		failLogin(w, r, status)
	}
}

// authLogout drops the session.
//
//	@Summary	Sign out
//	@Tags		amer
//	@Success	302	"to the provider, which returns to the admin, or there at once"
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/logout [post]
func (s *server) authLogout(w http.ResponseWriter, r *http.Request) {
	if serveSignIn(s.signIn.Handlers().Logout, homeWriter{w}, r) != 0 {
		s.fail(w, r, errOriginRefused)
	}
}

// failLogin brings the browser back to the admin, which says in its words what went wrong.
func failLogin(w http.ResponseWriter, r *http.Request, status int) {
	reason := "failed"
	switch status {
	case http.StatusBadRequest:
		reason = "expired"
	case http.StatusForbidden:
		reason = "refused"
	}
	w.Header().Del("Content-Type")
	http.Redirect(w, r, adminPrefix+"?sign_in="+reason, http.StatusFound)
}

// serveSignIn runs a handler of the sign-in but holds back its failure, whose status it returns, 0
// when it answered: a failure is told as every other one of the API.
func serveSignIn(handler http.HandlerFunc, w http.ResponseWriter, r *http.Request) int {
	answer := &failureWriter{ResponseWriter: w}
	handler(answer, r)
	return answer.failure
}

// homeWriter brings the browser back to the admin where the logout would leave it on its page, the
// provider having no logout of its own.
type homeWriter struct{ http.ResponseWriter }

func (w homeWriter) WriteHeader(status int) {
	if status == http.StatusNoContent {
		w.Header().Set("Location", adminPrefix)
		status = http.StatusFound
	}
	w.ResponseWriter.WriteHeader(status)
}

type failureWriter struct {
	http.ResponseWriter
	failure int
}

func (w *failureWriter) WriteHeader(status int) {
	if status >= http.StatusBadRequest {
		w.failure = status
		return
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *failureWriter) Write(content []byte) (int, error) {
	if w.failure != 0 {
		return len(content), nil
	}
	return w.ResponseWriter.Write(content)
}
