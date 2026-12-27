package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/auth"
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
//	@Success	200	{object}	object	"logged_in, authorized (the administrator), then roles (the provider's names), user and profile when signed in"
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
//	@Param		account		query	string	false	"Simulated sign-in only: the account picked"
//	@Produce	html
//	@Success	200	"simulated sign-in without account: the page offering the accounts"
//	@Success	302	"to the provider, or back once an account of the simulated sign-in is picked"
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
//	@Success	302	"to where the login was started from, with sign_in, the reason of a failure, when it failed: expired, refused or failed"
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
//	@Param		return_to	query		string	false	"Path of this instance to come back to"
//	@Param		return_to	formData	string	false	"The same, in a form"
//	@Success	302	"to the provider, which returns to signed-out, or back at once"
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/logout [post]
func (s *server) authLogout(w http.ResponseWriter, r *http.Request) {
	if serveSignIn(s.signIn.Handlers().Logout, w, r) != 0 {
		s.fail(w, r, errOriginRefused)
	}
}

// authSignedOut is where the provider returns after a logout.
//
//	@Summary	Come back from the provider's logout
//	@Tags		amer
//	@Success	302	"to where the logout was asked from, the admin by default"
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@x-access	"public"
//	@Router		/auth/signed-out [get]
func (s *server) authSignedOut(w http.ResponseWriter, r *http.Request) {
	auth.SignedOut(w, r)
}

// failLogin brings the browser back where it came from, which says in its words what went wrong.
func failLogin(w http.ResponseWriter, r *http.Request, status int) {
	reason := "failed"
	switch status {
	case http.StatusBadRequest:
		reason = "expired"
	case http.StatusForbidden:
		reason = "refused"
	}
	auth.FailedSignIn(w, r, reason)
}

// serveSignIn runs a handler of the sign-in but holds back its failure, whose status it returns, 0
// when it answered: a failure is told as every other one of the API.
func serveSignIn(handler http.HandlerFunc, w http.ResponseWriter, r *http.Request) int {
	answer := &failureWriter{ResponseWriter: w}
	handler(answer, r)
	return answer.failure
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
