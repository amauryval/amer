package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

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
		down      bool
		want      Caller
	}{
		{name: "no credential is a visitor, the provider is not asked", groups: []string{"admin"}, closed: true, want: Caller{Kind: Visitor}},
		{name: "administrator's session", groups: []string{"admin"}, session: true, want: Caller{Kind: SignedIn, Administrator: true}},
		{name: "session without the group is signed in, not administrator", session: true, want: Caller{Kind: SignedIn}},
		{name: "session of another group is not administrator", groups: []string{"guest"}, session: true, want: Caller{Kind: SignedIn}},
		{name: "renamed administrator role", adminRole: "boss", groups: []string{"boss"}, session: true, want: Caller{Kind: SignedIn, Administrator: true}},
		{name: "default role no longer admits once renamed", adminRole: "boss", groups: []string{"admin"}, session: true, want: Caller{Kind: SignedIn}},
		{name: "session ended at the provider is a visitor", groups: []string{"admin"}, session: true, disable: true, want: Caller{Kind: Visitor}},
		{name: "closed provider is unavailable", groups: []string{"admin"}, session: true, closed: true, want: Caller{Kind: Unavailable}},
		{name: "provider down is unavailable", groups: []string{"admin"}, session: true, down: true, want: Caller{Kind: Unavailable}},
		{name: "access token alone is a visitor", groups: []string{"admin"}, bearer: true, want: Caller{Kind: Visitor}},
		{name: "a basic credential beside the session keeps it", groups: []string{"admin"}, session: true, basic: true, want: Caller{Kind: SignedIn, Administrator: true}},
		{name: "administrator role name ignores case", groups: []string{"ADMIN"}, session: true, want: Caller{Kind: SignedIn, Administrator: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			provider := authtest.New(t, c.groups...)
			settings := setupSettings(provider.URL())
			if c.adminRole != "" {
				settings.AdminRole = c.adminRole
			}
			signIn := setupSignIn(t, settings)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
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
			if c.down {
				provider.Down()
			}
			before := req.Header.Clone()

			got := signIn.Caller(httptest.NewRecorder(), req)
			assert.Equal(t, c.want.Kind, got.Kind)
			assert.Equal(t, c.want.Administrator, got.Administrator)
			assert.Equal(t, before, req.Header)
		})
	}
}

func Test_SignIn_Caller_roles(t *testing.T) {
	cases := []struct {
		name   string
		groups []string
		want   []string
	}{
		{name: "roles are the provider's names", groups: []string{"Editor", "viewer"}, want: []string{"Editor", "viewer"}},
		{name: "unknown role is kept as named", groups: []string{"unknown"}, want: []string{"unknown"}},
		{name: "no role", want: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			provider := authtest.New(t, c.groups...)
			signIn := setupSignIn(t, setupSettings(provider.URL()))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
			req.AddCookie(setupSession(t, signIn))

			got := signIn.Caller(httptest.NewRecorder(), req)

			assert.Equal(t, SignedIn, got.Kind)
			assert.Equal(t, c.want, got.Roles)
		})
	}
}

func Test_SignIn_Session_roles(t *testing.T) {
	cases := []struct {
		name           string
		groups         []string
		wantAuthorized bool
		wantRoles      []string
	}{
		{name: "administrator is authorized", groups: []string{"admin"}, wantAuthorized: true, wantRoles: []string{"admin"}},
		{name: "other role is not authorized", groups: []string{"Editor"}, wantRoles: []string{"Editor"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			provider := authtest.New(t, c.groups...)
			signIn := setupSignIn(t, setupSettings(provider.URL()))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
			req.AddCookie(setupSession(t, signIn))
			rec := httptest.NewRecorder()

			signIn.Handlers().Session(rec, req)

			var info types.SessionInfo
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &info))
			assert.True(t, info.LoggedIn)
			assert.Equal(t, c.wantAuthorized, info.Authorized)
			assert.Equal(t, c.wantRoles, roleNames(info.Roles))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		})
	}
}

func roleNames(roles []types.Role) []string {
	var names []string
	for _, role := range roles {
		names = append(names, string(role))
	}
	return names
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

type withdrawal struct {
	change func(*authtest.Provider)
	wait   time.Duration
	want   Caller
}

func Test_SignIn_Caller_withdrawn(t *testing.T) {
	admin := Caller{Kind: SignedIn, Administrator: true, Roles: []string{"admin"}}
	cases := []struct {
		name  string
		steps []withdrawal
	}{
		{name: "account disabled at the provider keeps the administration for 15 s", steps: []withdrawal{
			{change: (*authtest.Provider).Disable, want: admin},
			{wait: 16 * time.Second, want: Caller{Kind: Visitor}},
		}},
		{name: "role lost at the provider is seen after 30 s", steps: []withdrawal{
			{change: func(p *authtest.Provider) { p.SignInAs("user-1", "", "") }, wait: 31 * time.Second, want: Caller{Kind: SignedIn}},
		}},
		{name: "role changed at the provider is seen after 30 s", steps: []withdrawal{
			{change: func(p *authtest.Provider) { p.SignInAs("user-1", "", "", "editor") }, wait: 31 * time.Second, want: Caller{Kind: SignedIn, Roles: []string{"editor"}}},
		}},
		{name: "provider down is unavailable, then back", steps: []withdrawal{
			{change: (*authtest.Provider).Down, wait: 16 * time.Second, want: Caller{Kind: Unavailable}},
			{change: (*authtest.Provider).Up, want: admin},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			started := time.Now()
			provider := authtest.New(t, "admin")
			synctest.Test(t, func(t *testing.T) {
				time.Sleep(time.Until(started))
				signIn := setupSignIn(t, setupSettings(provider.URL()))
				req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
				req.AddCookie(setupSession(t, signIn))
				check := func(want Caller) {
					got := signIn.Caller(httptest.NewRecorder(), req)
					assert.Equal(t, want.Kind, got.Kind)
					assert.Equal(t, want.Administrator, got.Administrator)
					assert.Equal(t, want.Roles, got.Roles)
				}
				check(admin)
				for _, s := range c.steps {
					if s.change != nil {
						s.change(provider)
					}
					time.Sleep(s.wait)
					check(s.want)
				}
			})
		})
	}
}
