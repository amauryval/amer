package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/goauth"
	"github.com/amauryval/goauth/types"
)

const (
	demoCookie   = "auth_demo_account"
	demoProvider = "demo"
	demoPrefix   = "demo-"
	demoAdmin    = demoPrefix + "admin"
	demoNone     = demoPrefix + "none"
)

// demoStyle follows the look of the admin, light or dark as the browser is.
const demoStyle = `
:root{color-scheme:light dark}
body{margin:0;min-height:100vh;display:grid;place-content:center;justify-items:center;gap:1.5rem;
font-family:system-ui,sans-serif;color:light-dark(#101216,#e9eaed);background:light-dark(#faf8f5,#17191d)}
h1{margin:0;font-size:1.5rem;font-weight:600}
ul{list-style:none;margin:0;padding:0;display:grid;gap:.75rem;width:min(20rem,calc(100vw - 2rem))}
a{display:block;padding:.875rem 1rem;border:1px solid light-dark(#cfcac2,#383b41);border-radius:.5rem;
text-align:center;overflow-wrap:anywhere;color:inherit;text-decoration:none;background:light-dark(#fff,#212429)}
a:hover,a:focus-visible{border-color:light-dark(#a86400,#eeb05c);outline:none;
box-shadow:0 0 0 1px light-dark(#a86400,#eeb05c)}
`

// demoPolicy lets the page load nothing but its own style.
var demoPolicy = func() string {
	sum := sha256.Sum256([]byte(demoStyle))
	return "default-src 'none'; style-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) +
		"'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
}()

var demoPage = template.Must(template.New("demo").Parse(`<!doctype html>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Amer</title>
<style>` + demoStyle + `</style>
<h1>Amer</h1>
<ul>{{range .}}<li><a href="{{.Link}}">{{.Name}}</a></li>{{end}}</ul>
`))

type demoChoice struct{ Name, Link string }

// demo is the simulated sign-in; roles names those the tables and functions name.
type demo struct {
	roles func() []string
	admin string // the path of the admin
}

// newCheckedDemo builds the simulated sign-in where it may run.
func newCheckedDemo(settings Settings, loopbackHost bool, base string, roles func() []string,
	logger *slog.Logger,
) (*SignIn, error) {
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
	return newDemo(base, roles, logger), nil
}

// newDemo simulates a provider: signing in is picking one of its accounts, without a password.
func newDemo(base string, roles func() []string, logger *slog.Logger) *SignIn {
	logger.Warn("Simulated sign-in: whoever signs in picks an account, without a password")
	d := demo{roles: roles, admin: base + adminPath}
	return &SignIn{
		identify: identifyDemoSession,
		admin:    d.admin,
		handlers: Handlers{
			Config:  serverFlowConfig,
			Session: demoSession,
			Login:   d.login,
			Logout:  d.logout,
		},
	}
}

// accounts are those offered: the administrator, a user of each role, and a user without any. A
// role whose account would take the name of another is left out.
func (d demo) accounts() []string {
	accounts := []string{demoAdmin}
	for _, role := range d.roles() {
		if name := demoPrefix + role; name != demoAdmin && name != demoNone {
			accounts = append(accounts, name)
		}
	}
	return append(accounts, demoNone)
}

// identifyDemoSession is identifyDemo, a simulated session naming the same caller each time.
func identifyDemoSession(w http.ResponseWriter, r *http.Request) (types.SessionInfo, recheck, error) {
	session, err := identifyDemo(w, r)
	return session, func(context.Context) (types.SessionInfo, error) { return session, nil }, err
}

// identifyDemo reads the account the cookie names, whether or not a table still names its role.
func identifyDemo(_ http.ResponseWriter, r *http.Request) (types.SessionInfo, error) {
	cookie, err := r.Cookie(demoCookie)
	if err != nil {
		return types.SessionInfo{}, nil
	}
	name, err := url.QueryUnescape(cookie.Value)
	role, known := strings.CutPrefix(name, demoPrefix)
	if err != nil || !known || strings.TrimSpace(role) == "" {
		return types.SessionInfo{}, nil
	}
	session := types.SessionInfo{
		LoggedIn: true,
		User:     &types.UserInfo{Provider: demoProvider, ID: name},
		Profile:  &types.Profile{Username: name},
	}
	switch name {
	case demoNone:
	case demoAdmin:
		session.Authorized, session.Roles = true, []types.Role{types.RoleAdmin}
		session.User.Roles = []string{string(types.RoleAdmin)}
	default:
		session.User.Roles = []string{role}
	}
	return session, nil
}

func serverFlowConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, goauth.ClientConfig{ServerFlow: true, LoginPath: goauth.LoginPath, LogoutPath: goauth.LogoutPath})
}

func demoSession(w http.ResponseWriter, r *http.Request) {
	session, _ := identifyDemo(w, r)
	writeSession(w, session)
}

func (d demo) login(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if !query.Has("account") {
		d.choose(w, returnPath(query.Get(returnParam), d.admin))
		return
	}
	if name := query.Get("account"); slices.Contains(d.accounts(), name) {
		setDemoCookie(w, url.QueryEscape(name), 0)
	} else {
		setDemoCookie(w, "", -1)
	}
	http.Redirect(w, r, returnPath(query.Get(returnParam), d.admin), http.StatusFound)
}

// choose serves the accounts by their names alone: the server writes no sentence.
func (d demo) choose(w http.ResponseWriter, returnTo string) {
	accounts := d.accounts()
	choices := make([]demoChoice, len(accounts))
	for i, name := range accounts {
		query := url.Values{"account": {name}, returnParam: {returnTo}}
		choices[i] = demoChoice{Name: name, Link: "login?" + query.Encode()}
	}
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	header.Set("Content-Security-Policy", demoPolicy)
	_ = demoPage.Execute(w, choices)
}

func (d demo) logout(w http.ResponseWriter, r *http.Request) {
	setDemoCookie(w, "", -1)
	http.Redirect(w, r, requestedPath(r, d.admin), http.StatusFound)
}

func setDemoCookie(w http.ResponseWriter, value string, maxAge int) {
	w.Header().Set("Cache-Control", "no-store")
	http.SetCookie(w, &http.Cookie{Name: demoCookie, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		SameSite: http.SameSiteLaxMode})
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(body)
}
