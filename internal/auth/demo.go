package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/amauryval/goauth"
	"github.com/amauryval/goauth/types"
)

const (
	demoCookie   = "auth_demo_role"
	demoProvider = "demo"
	demoUser     = "demo-admin"
)

// newCheckedDemo builds the simulated sign-in where it may run.
func newCheckedDemo(settings Settings, loopbackHost bool, logger *slog.Logger) (*SignIn, error) {
	var configured []string
	for _, v := range settings.providerVariables() {
		if v.value != "" {
			configured = append(configured, v.name)
		}
	}
	if len(configured) > 0 {
		return nil, fmt.Errorf("%s simulates the sign-in: unset %s", DemoEnv, strings.Join(configured, ", "))
	}
	if !loopbackHost {
		return nil, errors.New(DemoEnv + " simulates the sign-in: it runs on a loopback host only")
	}
	if !demoCompiled {
		return nil, fmt.Errorf("%s simulates the sign-in and is left out of this binary: rebuild it with -tags %s",
			DemoEnv, goauth.DemoBuildTag)
	}
	return newDemo(logger), nil
}

// newDemo simulates a provider: signing in, without any page, makes one the administrator.
func newDemo(logger *slog.Logger) *SignIn {
	logger.Warn("Simulated sign-in: whoever signs in is the administrator, without a password")
	return &SignIn{
		require: requireDemo,
		handlers: Handlers{
			Config:  demoConfig,
			Session: demoSession,
			Login:   demoLogin,
			Logout:  demoLogout,
		},
	}
}

func signedInDemo(r *http.Request) bool {
	cookie, err := r.Cookie(demoCookie)
	return err == nil && types.Role(cookie.Value) == types.RoleAdmin
}

func requireDemo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !signedInDemo(r) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func demoConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, goauth.ClientConfig{ServerFlow: true, LoginPath: goauth.LoginPath, LogoutPath: goauth.LogoutPath})
}

func demoSession(w http.ResponseWriter, r *http.Request) {
	var session types.SessionInfo
	if signedInDemo(r) {
		session = types.SessionInfo{
			LoggedIn:   true,
			Authorized: true,
			Roles:      []types.Role{types.RoleAdmin},
			User:       &types.UserInfo{Provider: demoProvider, ID: demoUser},
			Profile:    &types.Profile{Username: demoUser},
		}
	}
	writeJSON(w, session)
}

func demoLogin(w http.ResponseWriter, r *http.Request) {
	setDemoCookie(w, string(types.RoleAdmin), 0)
	http.Redirect(w, r, returnPath(r.URL.Query().Get("return_to")), http.StatusFound)
}

func demoLogout(w http.ResponseWriter, r *http.Request) {
	setDemoCookie(w, "", -1)
	http.Redirect(w, r, adminPath, http.StatusFound)
}

func setDemoCookie(w http.ResponseWriter, value string, maxAge int) {
	w.Header().Set("Cache-Control", "no-store")
	http.SetCookie(w, &http.Cookie{Name: demoCookie, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		SameSite: http.SameSiteLaxMode})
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

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(body)
}
