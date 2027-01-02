package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

func Test_SignIn_Session(t *testing.T) {
	admin := Caller{Kind: SignedIn, Administrator: true, Roles: []string{"admin"}}
	cases := []struct {
		name  string
		steps []withdrawal
	}{
		{name: "the second function gives the same caller while the session holds", steps: []withdrawal{
			{want: admin},
		}},
		{name: "session ended at the provider is a visitor after 16 s", steps: []withdrawal{
			{change: (*authtest.Provider).Disable, want: admin},
			{wait: 16 * time.Second, want: Caller{Kind: Visitor}},
		}},
		{name: "provider down is unavailable after 16 s, then back", steps: []withdrawal{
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
				first, again := signIn.Session(httptest.NewRecorder(), req)
				require.NotNil(t, again)
				assert.Equal(t, first, again(t.Context()))
				for _, s := range c.steps {
					if s.change != nil {
						s.change(provider)
					}
					time.Sleep(s.wait)
					got := again(t.Context())
					assert.Equal(t, s.want.Kind, got.Kind)
					assert.Equal(t, s.want.Administrator, got.Administrator)
					assert.Equal(t, s.want.Roles, got.Roles)
				}
			})
		})
	}
}

func Test_SignIn_Session_unavailable(t *testing.T) {
	provider := authtest.New(t, "admin")
	signIn := setupDownSignIn(t, provider)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "x"})
	rec := httptest.NewRecorder()

	caller, again := signIn.Session(rec, req)

	assert.Equal(t, Caller{Kind: Unavailable}, caller)
	assert.Nil(t, again)
	assert.Empty(t, rec.Header().Values("Set-Cookie"))
}

func Test_newDemo_sessionRecheck(t *testing.T) {
	signIn := setupDemo()
	cookie := setupDemoCookie(t, signIn, "demo-admin")

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
	req.AddCookie(cookie)
	first, again := signIn.Session(httptest.NewRecorder(), req)
	require.NotNil(t, again)
	assert.Equal(t, SignedIn, first.Kind)
	assert.True(t, first.Administrator)
	assert.Equal(t, first, again(t.Context()))

	visitor := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
	caller, recheck := signIn.Session(httptest.NewRecorder(), visitor)
	assert.Equal(t, Caller{Kind: Visitor}, caller)
	assert.Nil(t, recheck)
}
