package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amauryval/goauth/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

func Test_SignIn_Caller(t *testing.T) {
	cases := []struct {
		name      string
		groups    []string
		adminRole string
		session   bool
		bearer    bool
		basic     bool
		disable   bool
		closed    bool
		want      Caller
	}{
		{name: "no credential is a visitor, the provider is not asked", groups: []string{"admin"}, closed: true, want: Visitor},
		{name: "administrator's session", groups: []string{"admin"}, session: true, want: Administrator},
		{name: "session without the group is a stranger", session: true, want: Stranger},
		{name: "session of another group is a stranger", groups: []string{"guest"}, session: true, want: Stranger},
		{name: "renamed administrator role", adminRole: "boss", groups: []string{"boss"}, session: true, want: Administrator},
		{name: "default role no longer admits once renamed", adminRole: "boss", groups: []string{"admin"}, session: true, want: Stranger},
		{name: "disabled account is a visitor", groups: []string{"admin"}, session: true, disable: true, want: Visitor},
		{name: "closed provider is unavailable", groups: []string{"admin"}, session: true, closed: true, want: Unavailable},
		{name: "access token alone is a visitor", groups: []string{"admin"}, bearer: true, want: Visitor},
		{name: "a basic credential beside the session keeps it", groups: []string{"admin"}, session: true, basic: true, want: Administrator},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			provider := authtest.New(t, c.groups...)
			settings := setupSettings(provider.URL())
			if c.adminRole != "" {
				settings.AdminRole = c.adminRole
			}
			signIn := setupSignIn(t, settings)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/_/", nil)
			if c.session {
				req.AddCookie(setupSession(t, signIn))
			}
			if c.bearer {
				req.Header.Set("Authorization", "Bearer "+provider.AccessToken())
			}
			if c.basic {
				req.Header.Set("Authorization", "Basic x")
			}
			if c.disable {
				provider.Disable()
			}
			if c.closed {
				provider.Close()
			}
			before := req.Header.Clone()

			assert.Equal(t, c.want, signIn.Caller(httptest.NewRecorder(), req))
			assert.Equal(t, before, req.Header)
		})
	}
}

func Test_SignIn_Session_token(t *testing.T) {
	provider := authtest.New(t, "admin")
	signIn := setupSignIn(t, setupSettings(provider.URL()))
	answer := func(authorization string) string {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		rec := httptest.NewRecorder()
		signIn.Handlers().Session(rec, req)
		return rec.Body.String()
	}

	signedOut := answer("")
	withToken := answer("Bearer " + provider.AccessToken())

	assert.JSONEq(t, signedOut, withToken)
	var info types.SessionInfo
	require.NoError(t, json.Unmarshal([]byte(withToken), &info))
	assert.False(t, info.LoggedIn)
	assert.False(t, info.Authorized)
}

func setupRequire(status int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Set-Cookie", "session=renewed")
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("WWW-Authenticate", "Bearer")
			if status != 0 {
				w.WriteHeader(status)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Test_SignIn_Caller_headers(t *testing.T) {
	cases := []struct {
		name   string
		status int
		want   Caller
	}{
		{name: "admitted", want: Administrator},
		{name: "visitor refused", status: http.StatusUnauthorized, want: Visitor},
		{name: "stranger refused", status: http.StatusForbidden, want: Stranger},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := &SignIn{require: setupRequire(c.status)}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/_/", nil)
			req.Header.Set("Cookie", "session=stale")
			rec := httptest.NewRecorder()

			assert.Equal(t, c.want, signIn.Caller(rec, req))
			assert.Empty(t, rec.Header().Values("Content-Type"))
			assert.Empty(t, rec.Header().Values("WWW-Authenticate"))
			assert.Equal(t, []string{"session=renewed"}, rec.Header().Values("Set-Cookie"))
		})
	}
}
