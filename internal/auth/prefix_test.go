package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

const prefixAdmin = "/amer/admin/"

func Test_returnPath_prefixed(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "empty goes to the admin of the prefix", path: "", want: prefixAdmin},
		{name: "a path of the instance is kept as given", path: "/books", want: "/books"},
		{name: "a path under the prefix is not prefixed again", path: "/amer/admin/tables", want: "/amer/admin/tables"},
		{name: "protocol-relative goes to the admin of the prefix", path: "//x", want: prefixAdmin},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, returnPath(c.path, prefixAdmin))
		})
	}
}

func Test_FailedSignIn_prefixed(t *testing.T) {
	cases := []struct {
		name   string
		target string
		reason string
		want   string
	}{
		{name: "no return goes to the admin of the prefix", target: "/api/auth/callback", reason: "failed", want: "/amer/admin/?sign_in=failed"},
		{name: "return kept as given", target: "/api/auth/callback?return_to=/books", reason: "refused", want: "/books?sign_in=refused"},
		{name: "return under the prefix not prefixed again", target: "/api/auth/callback?return_to=/amer/admin/tables", reason: "expired", want: "/amer/admin/tables?sign_in=expired"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, c.target, nil)
			rec := httptest.NewRecorder()

			FailedSignIn(rec, req, prefixAdmin, c.reason)

			assert.Equal(t, http.StatusFound, rec.Code)
			assert.Equal(t, c.want, rec.Header().Get("Location"))
		})
	}
}

func Test_SignedOut_prefixed(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/signed-out", nil)
	rec := httptest.NewRecorder()

	SignedOut(rec, req, prefixAdmin)

	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, prefixAdmin, rec.Header().Get("Location"))
}

func Test_newDemo_prefixed(t *testing.T) {
	login := newDemo("/amer", func() []string { return []string{"a"} }, setupLogger()).Handlers().Login
	target := "/api/auth/login?" + url.Values{"account": {"demo-a"}}.Encode()
	rec := httptest.NewRecorder()

	login(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, prefixAdmin, rec.Header().Get("Location"))
}

func Test_newProvider_prefixed(t *testing.T) {
	provider := authtest.New(t)
	signIn, err := New(t.Context(), setupSettings(provider.URL()), true, "/amer", noRoles, setupLogger())
	require.NoError(t, err)

	login := serveRecorded(t, signIn.Handlers().Login, "/api/auth/login?return_to=/amer/admin/")
	require.Equal(t, http.StatusFound, login.Code)
	authorize, err := url.Parse(login.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "http://127.0.0.1/amer/api/auth/callback", authorize.Query().Get("redirect_uri"))
}
