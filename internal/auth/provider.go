package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/amauryval/goauth"
	"github.com/amauryval/goauth/authorization"
	"github.com/amauryval/goauth/browser"
	"github.com/amauryval/goauth/provider"
	"github.com/amauryval/goauth/types"
	"github.com/amauryval/goauth/verifier"
)

const (
	signedOutPath  = apiRoot + goauth.Root + "/signed-out"
	attemptTimeout = 10 * time.Second
	firstRetry     = time.Second
	longestRetry   = time.Minute

	// The cookies of goauth, which it names nowhere in its interface.
	sessionCookie = "goauth_session"
	pendingCookie = "goauth_login"
)

// assembly is all that opening the provider takes, read once from settings checked.
type assembly struct {
	settings Settings
	kind     provider.Provider
	secret   []byte
	origin   string
	base     string // the prefix of the addresses of the instance
	insecure bool
	logger   *slog.Logger
}

// openProvider is the provider once it answered.
type openProvider struct {
	verifier *verifier.Verifier
	flow     *browser.Flow
}

// liveProvider is the provider once it answered, nil before.
type liveProvider struct{ atomic.Pointer[openProvider] }

func newProvider(ctx context.Context, settings Settings, base string, logger *slog.Logger) (
	*SignIn, error,
) {
	if err := settings.validate(); err != nil {
		return nil, err
	}
	redirect, err := originOf(RedirectURLEnv, settings.RedirectURL)
	if err != nil {
		return nil, err
	}
	issuer, err := originOf(IssuerEnv, settings.Issuer)
	if err != nil {
		return nil, err
	}
	kind, secret, err := settings.checkProvider(issuer)
	if err != nil {
		return nil, err
	}
	a := assembly{settings: settings, kind: kind, secret: secret, origin: redirect.String(), base: base,
		insecure: redirect.Scheme == "http", logger: logger}
	live := &liveProvider{}
	signIn := &SignIn{providerOrigin: issuer.String(), secureCookies: !a.insecure, identify: live.identify,
		admin: base + adminPath}
	signIn.handlers = signIn.providerHandlers(live)
	if a.connect(ctx, live) {
		logger.Info("Sign-in through the provider", "provider", settings.Provider, "issuer", issuer.String())
	} else {
		go a.reconnect(ctx, live)
	}
	return signIn, nil
}

// open asks the provider for its endpoints and keys, and builds the flow over them.
func (a assembly) open(ctx context.Context) (*openProvider, error) {
	authorizer := authorization.FromTokenNames(map[string]types.Role{a.settings.adminRole(): types.RoleAdmin})
	tokens, err := verifier.New(ctx, authorizer, verifier.Config{
		IssuerURL:            a.settings.Issuer,
		Audience:             a.settings.Audience,
		RolesClaim:           a.kind.RolesClaim(),
		RolesFromUserInfo:    a.kind.RolesFromUserInfo(),
		ClientSecret:         a.settings.ClientSecret,
		RequireIntrospection: true,
		IntrospectionTTL:     introspectionTTL,
		Logger:               a.logger,
	})
	if err != nil {
		return nil, err
	}
	flow, err := browser.New(browser.Config{
		Endpoints:       tokens.Endpoints(),
		IDTokens:        tokens,
		ClientID:        a.settings.Audience,
		ClientSecret:    a.settings.ClientSecret,
		RedirectURL:     a.origin + a.base + apiRoot + goauth.CallbackPath,
		Scopes:          a.kind.Scopes(),
		Secret:          a.secret,
		InsecureCookies: a.insecure,
		PostLoginPath:   a.base + adminPath,
		PostLogoutURL:   a.origin + a.base + signedOutPath,
		Logger:          a.logger,
	})
	if err != nil {
		return nil, err
	}
	if a.insecure {
		a.logger.Warn("Session cookies are sent without the Secure attribute, they travel in cleartext")
	}
	return &openProvider{verifier: tokens, flow: flow}, nil
}

func (a assembly) connect(ctx context.Context, live *liveProvider) bool {
	attempt, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	opened, err := a.open(attempt)
	if err != nil {
		a.logger.Warn("The sign-in provider does not answer: nobody can sign in", "error", err)
		return false
	}
	live.Store(opened)
	return true
}

// reconnect asks the provider again, ever less often, until it answers or ctx is done.
func (a assembly) reconnect(ctx context.Context, live *liveProvider) {
	for delay := firstRetry; ; delay = min(2*delay, longestRetry) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		if a.connect(ctx, live) {
			a.logger.Info("The sign-in provider answers again")
			return
		}
	}
}

// verify asks who the cookie of the request names, with the token it read; both are empty when
// signed out.
func (p *openProvider) verify(w http.ResponseWriter, r *http.Request) (types.SessionInfo, string, error) {
	token := p.flow.Token(w, r)
	session, err := p.check(r.Context(), token)
	if err != nil || !session.LoggedIn {
		return session, "", err
	}
	return session, token, nil
}

// check asks who the token names, empty once it is no longer valid.
func (p *openProvider) check(ctx context.Context, token string) (types.SessionInfo, error) {
	session, err := p.verifier.Verify(ctx, token)
	switch {
	case errors.Is(err, types.ErrAuthorization):
		return types.SessionInfo{}, err
	case err != nil:
		return types.SessionInfo{}, nil
	}
	return session, nil
}

// identify takes a request without a session for a visitor's, whether the provider answers or not.
func (l *liveProvider) identify(w http.ResponseWriter, r *http.Request) (types.SessionInfo, recheck, error) {
	opened := l.Load()
	if opened == nil {
		if _, err := r.Cookie(sessionCookie); err != nil {
			return types.SessionInfo{}, nil, nil
		}
		return types.SessionInfo{}, nil, types.ErrAuthorization
	}
	session, token, err := opened.verify(w, r)
	again := func(ctx context.Context) (types.SessionInfo, error) { return opened.check(ctx, token) }
	return session, again, err
}
