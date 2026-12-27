package auth

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/amauryval/goauth"
	"github.com/amauryval/goauth/types"
)

const (
	apiRoot          = "/api"
	adminPath        = "/_/"
	introspectionTTL = 15 * time.Second

	// noGuestRole is a name no provider grants: the engine knows the administrator alone.
	noGuestRole = "\x00"
)

// Handlers answers the routes of the sign-in; Callback is nil when nothing comes back to it.
type Handlers struct {
	Config, Session, Login, Callback, Logout http.HandlerFunc
}

// SignIn is the sign-in of an instance, through a provider or simulated.
type SignIn struct {
	require        func(http.Handler) http.Handler
	handlers       Handlers
	providerOrigin string
}

// New builds the sign-in the settings describe. It asks the provider, and fails when it cannot.
// The simulated one needs a loopback host.
func New(ctx context.Context, settings Settings, loopbackHost bool, logger *slog.Logger) (*SignIn, error) {
	var signIn *SignIn
	var err error
	if settings.Demo {
		signIn, err = newCheckedDemo(settings, loopbackHost, logger)
	} else {
		signIn, err = newProvider(ctx, settings, logger)
	}
	if err != nil {
		return nil, fmt.Errorf("sign-in: %w", err)
	}
	return signIn, nil
}

// Handlers returns the handlers of the sign-in's routes.
func (s *SignIn) Handlers() Handlers {
	return s.handlers
}

// ProviderOrigin is where a logout may send the browser, empty when there is no provider.
func (s *SignIn) ProviderOrigin() string {
	return s.providerOrigin
}

func newProvider(ctx context.Context, settings Settings, logger *slog.Logger) (*SignIn, error) {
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
	provider, err := goauth.New(ctx, providerSettings(settings, redirect.String(), redirect.Scheme == "http"), logger)
	if err != nil {
		return nil, fmt.Errorf("set up the provider: %w", err)
	}
	logger.Info("Sign-in through the provider", "provider", settings.Provider, "issuer", issuer.String())
	return &SignIn{
		require: func(next http.Handler) http.Handler {
			return cookieOnly(provider.RequireAnyRole(types.RoleAdmin)(next))
		},
		providerOrigin: issuer.String(),
		handlers: Handlers{
			Config:   provider.ConfigHandler(),
			Session:  cookieOnly(provider.SessionHandler()),
			Login:    provider.LoginHandler(),
			Callback: provider.CallbackHandler(),
			Logout:   provider.LogoutHandler(),
		},
	}, nil
}

// cookieOnly leaves out the token a request presents in a header, which goauth takes beside its cookie.
func cookieOnly(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			r = r.Clone(r.Context())
			r.Header.Del("Authorization")
		}
		next.ServeHTTP(w, r)
	}
}

func providerSettings(settings Settings, origin string, insecure bool) goauth.Settings {
	browser := []goauth.BrowserOption{
		goauth.WithPostLoginPath(adminPath),
		goauth.WithPostLogoutURL(origin + adminPath),
		goauth.WithInsecureCookies(insecure),
	}
	var secret []byte
	if settings.CookieSecretFile != "" {
		browser = append(browser, goauth.WithSecretFile(settings.CookieSecretFile))
	} else {
		secret = []byte(settings.CookieSecret)
	}
	return goauth.NewSettings(
		goauth.WithProvider(settings.Provider),
		goauth.WithIssuer(settings.Issuer),
		goauth.WithAudience(settings.Audience),
		goauth.WithAdminRole(settings.AdminRole),
		goauth.WithGuestRole(noGuestRole),
		goauth.WithClientSecret(settings.ClientSecret),
		goauth.WithRequireIntrospection(true),
		goauth.WithIntrospectionTTL(introspectionTTL),
		goauth.WithBrowser(origin+apiRoot+goauth.CallbackPath, secret, browser...),
	)
}
