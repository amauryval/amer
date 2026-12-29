package auth

import (
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	returnCookie   = "amer_return_to"
	returnParam    = "return_to"
	returnLifetime = 15 * time.Minute
)

// FailedSignIn brings the browser back where the login was started from, the admin when it cannot be
// told, with its reason.
func FailedSignIn(w http.ResponseWriter, r *http.Request, admin, reason string) {
	path := keptPath(r, admin)
	if asked := r.URL.Query().Get(returnParam); asked != "" {
		path = returnPath(asked, admin)
	}
	target, err := url.Parse(path)
	if err != nil {
		target = &url.URL{Path: admin}
	}
	query := target.Query()
	query.Set("sign_in", reason)
	target.RawQuery = query.Encode()
	forgetReturn(w, false)
	w.Header().Del("Content-Type")
	http.Redirect(w, r, target.String(), http.StatusFound)
}

// SignedOut brings the browser back where the logout was asked from, the provider being done.
func SignedOut(w http.ResponseWriter, r *http.Request, admin string) {
	path := keptPath(r, admin)
	forgetReturn(w, false)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, path, http.StatusFound)
}

// returnPath keeps a return on this instance, the admin otherwise. It holds its prefix already.
func returnPath(path, admin string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, `\`) {
		return admin
	}
	if _, err := url.Parse(path); err != nil {
		return admin
	}
	return path
}

// requestedPath is where the request, its query or its form, asks to come back.
func requestedPath(r *http.Request, admin string) string {
	return returnPath(r.FormValue(returnParam), admin)
}

func keptPath(r *http.Request, admin string) string {
	cookie, err := r.Cookie(returnCookie)
	if err != nil {
		return admin
	}
	path, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return admin
	}
	return returnPath(path, admin)
}

// keepReturn remembers where to come back while the browser is at the provider.
func (s *SignIn) keepReturn(w http.ResponseWriter, r *http.Request) {
	path := requestedPath(r, s.admin)
	if path == s.admin {
		s.forgetCarriedReturn(w, r)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: returnCookie, Value: url.QueryEscape(path), Path: "/",
		MaxAge: int(returnLifetime.Seconds()), HttpOnly: true, Secure: s.secureCookies,
		SameSite: http.SameSiteLaxMode})
}

func (s *SignIn) forgetCarriedReturn(w http.ResponseWriter, r *http.Request) {
	if _, err := r.Cookie(returnCookie); err == nil {
		forgetReturn(w, s.secureCookies)
	}
}

func forgetReturn(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: returnCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure,
		SameSite: http.SameSiteLaxMode})
}
