package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth/authtest"
)

func setupReturnCookie(path string) *http.Cookie {
	return &http.Cookie{Name: returnCookie, Value: url.QueryEscape(path)}
}

func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

func Test_returnPath(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "empty goes to the admin", path: "", want: "/admin/"},
		{name: "relative goes to the admin", path: "x", want: "/admin/"},
		{name: "protocol-relative goes to the admin", path: "//x", want: "/admin/"},
		{name: "another origin goes to the admin", path: "https://x", want: "/admin/"},
		{name: "backslash goes to the admin", path: `/\x`, want: "/admin/"},
		{name: "tab goes to the admin", path: "/x\ty", want: "/admin/"},
		{name: "a path of this instance is kept", path: "/x?a=1", want: "/x?a=1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, returnPath(c.path, "/admin/"))
		})
	}
}

func Test_FailedSignIn(t *testing.T) {
	cases := []struct {
		name   string
		target string
		kept   string
		reason string
		want   string
	}{
		{name: "expired goes back to the kept path", kept: "/x", reason: "expired", want: "/x?sign_in=expired"},
		{name: "refused goes back to the kept path", kept: "/x", reason: "refused", want: "/x?sign_in=refused"},
		{name: "failed goes back to the asked path", target: "/api/auth/callback?return_to=/x%3Fa%3D1", kept: "/y", reason: "failed", want: "/x?a=1&sign_in=failed"},
		{name: "no kept path goes to the admin", reason: "failed", want: "/admin/?sign_in=failed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			target := c.target
			if target == "" {
				target = "/api/auth/callback"
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
			if c.kept != "" {
				req.AddCookie(setupReturnCookie(c.kept))
			}
			rec := httptest.NewRecorder()

			FailedSignIn(rec, req, "/admin/", c.reason)

			assert.Equal(t, http.StatusFound, rec.Code)
			assert.Equal(t, c.want, rec.Header().Get("Location"))
			cleared := cookieNamed(rec, returnCookie)
			if assert.NotNil(t, cleared) {
				assert.Less(t, cleared.MaxAge, 0)
			}
		})
	}
}

func Test_SignedOut(t *testing.T) {
	cases := []struct {
		name string
		kept string
		want string
	}{
		{name: "comes back to the kept path", kept: "/x", want: "/x"},
		{name: "without kept path goes to the admin", want: "/admin/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/signed-out", nil)
			if c.kept != "" {
				req.AddCookie(setupReturnCookie(c.kept))
			}
			rec := httptest.NewRecorder()

			SignedOut(rec, req, "/admin/")

			assert.Equal(t, http.StatusFound, rec.Code)
			assert.Equal(t, c.want, rec.Header().Get("Location"))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			cleared := cookieNamed(rec, returnCookie)
			if assert.NotNil(t, cleared) {
				assert.Less(t, cleared.MaxAge, 0)
			}
		})
	}
}

func Test_SignIn_logoutReturn(t *testing.T) {
	signIn := setupDownSignIn(t, authtest.New(t))
	cases := []struct {
		name  string
		query string
		form  url.Values
		want  string
	}{
		{name: "return_to from the query", query: "/x?a=1", want: "/x?a=1"},
		{name: "return_to from the form", form: url.Values{"return_to": {"/y"}}, want: "/y"},
		{name: "protocol-relative goes to the admin", query: "//x", want: "/admin/"},
		{name: "no return_to goes to the admin", want: "/admin/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			target := "/api/auth/logout"
			if c.query != "" {
				target += "?" + url.Values{"return_to": {c.query}}.Encode()
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, strings.NewReader(c.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()

			signIn.Handlers().Logout(rec, req)

			assert.Equal(t, http.StatusFound, rec.Code)
			assert.Equal(t, c.want, rec.Header().Get("Location"))
		})
	}
}

func Test_signOutWriter_WriteHeader(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		wantStatus   int
		wantLocation string
		wantKept     bool
	}{
		{name: "provider without end session sends back at once", status: http.StatusNoContent, wantStatus: http.StatusFound, wantLocation: "/x?a=1"},
		{name: "provider's own logout keeps the place", status: http.StatusFound, wantStatus: http.StatusFound, wantKept: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/auth/logout?"+url.Values{"return_to": {"/x?a=1"}}.Encode(), nil)
			rec := httptest.NewRecorder()
			writer := &signOutWriter{ResponseWriter: rec, signIn: &SignIn{}, request: req}

			writer.WriteHeader(c.status)

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantLocation, rec.Header().Get("Location"))
			if c.wantKept {
				kept := cookieNamed(rec, returnCookie)
				if assert.NotNil(t, kept) {
					assert.Equal(t, url.QueryEscape("/x?a=1"), kept.Value)
					assert.Greater(t, kept.MaxAge, 0)
				}
			}
		})
	}
}
