package auth

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/amauryval/goauth/types"
)

const (
	apiRoot          = "/api"
	adminPath        = "/admin/"
	introspectionTTL = 15 * time.Second
)

// Handlers answers the routes of the sign-in; Callback is nil when nothing comes back to it.
type Handlers struct {
	Config, Session, Login, Callback, Logout http.HandlerFunc
}

// identifier tells what a request's session says, empty when signed out, and fails with
// types.ErrAuthorization when the provider cannot be asked. A session found comes with its recheck.
type identifier func(http.ResponseWriter, *http.Request) (types.SessionInfo, recheck, error)

// recheck asks again about the session found, renewing nothing.
type recheck func(context.Context) (types.SessionInfo, error)

// SignIn is the sign-in of an instance, through a provider or simulated.
type SignIn struct {
	handlers       Handlers
	identify       identifier
	providerOrigin string
	secureCookies  bool
	admin          string // the path of the admin, where a browser with nowhere else to go lands
}

// New builds the sign-in the settings describe, and fails on settings that cannot work. A provider
// that does not answer is asked again until ctx is done. The simulated one needs a loopback host,
// and offers a user of each role roles names when its page is served. base is the prefix of the
// addresses of the instance, "" for none.
func New(ctx context.Context, settings Settings, loopbackHost bool, base string, roles func() []string,
	logger *slog.Logger,
) (*SignIn, error) {
	var signIn *SignIn
	var err error
	if settings.Demo {
		signIn, err = newCheckedDemo(settings, loopbackHost, base, roles, logger)
	} else {
		signIn, err = newProvider(ctx, settings, base, logger)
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

// IsLoopback reports whether a host name, without port, designates the machine itself.
func IsLoopback(name string) bool {
	return strings.EqualFold(name, "localhost") || net.ParseIP(name).IsLoopback()
}
