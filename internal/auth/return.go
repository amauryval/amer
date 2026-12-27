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

// FailedSignIn brings the browser back where the login was started from, with its reason.
func FailedSignIn(w http.ResponseWriter, r *http.Request, reason string) {
	path := keptPath(r)
	if asked := r.URL.Query().Get(returnParam); asked != "" {
		path = returnPath(asked)
	}
	target, err := url.Parse(path)
	if err != nil {
		target = &url.URL{Path: adminPath}
	}
	query := target.Query()
	query.Set("sign_in", reason)
	target.RawQuery = query.Encode()
	forgetReturn(w, false)
	w.Header().Del("Content-Type")
	http.Redirect(w, r, target.String(), http.StatusFound)
}

// SignedOut brings the browser back where the logout was asked from, the provider being done.
func SignedOut(w http.ResponseWriter, r *http.Request) {
	path := keptPath(r)
	forgetReturn(w, false)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, path, http.StatusFound)
}

// returnPath keeps a return on this instance, the admin otherwise.
func returnPath(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, `\`) {
		return adminPath
	}
	if _, err := url.Parse(path); err != nil {
		return adminPath
	}
	return path
}

// requestedPath is where the request, its query or its form, asks to come back.
func requestedPath(r *http.Request) string {
	return returnPath(r.FormValue(returnParam))
}

func keptPath(r *http.Request) string {
	cookie, err := r.Cookie(returnCookie)
	if err != nil {
		return adminPath
	}
	path, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return adminPath
	}
	return returnPath(path)
}

// keepReturn remembers where to come back while the browser is at the provider.
func (s *SignIn) keepReturn(w http.ResponseWriter, r *http.Request) {
	path := requestedPath(r)
	if path == adminPath {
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
