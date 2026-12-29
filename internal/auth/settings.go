// Package auth tells who is asking: someone signed in through an OIDC provider, or the simulated
// sign-in of a development build, with their roles, and everyone else, a visitor.
package auth

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/amauryval/goauth/provider"
	"github.com/amauryval/goauth/types"
)

// The variables the ready binary reads the settings from, named by the errors.
const (
	ProviderEnv         = "AUTH_PROVIDER"
	IssuerEnv           = "AUTH_ISSUER"
	AudienceEnv         = "AUTH_AUDIENCE"
	AdminRoleEnv        = "AUTH_ADMIN_ROLE"
	RedirectURLEnv      = "AUTH_REDIRECT_URL"
	ClientSecretEnv     = "AUTH_CLIENT_SECRET"
	CookieSecretEnv     = "AUTH_COOKIE_SECRET"
	CookieSecretFileEnv = "AUTH_COOKIE_SECRET_FILE"
	DemoEnv             = "AUTH_DEMO"
)

const minimumSecretLength = 32

// Settings is how the administrator signs in. Each field names the variable of the ready binary.
type Settings struct {
	Provider         string // AUTH_PROVIDER: "pocketid" or "zitadel"
	Issuer           string // AUTH_ISSUER: the provider's address
	Audience         string // AUTH_AUDIENCE: the client id of this instance at the provider
	AdminRole        string // AUTH_ADMIN_ROLE: the administrator's role there, "admin" when empty
	ClientSecret     string // AUTH_CLIENT_SECRET: the client's secret at the provider
	RedirectURL      string // AUTH_REDIRECT_URL: the public address of the instance
	CookieSecret     string // AUTH_COOKIE_SECRET: what seals the cookie, 32 bytes at least
	CookieSecretFile string // AUTH_COOKIE_SECRET_FILE: a file holding it, instead
	Demo             bool   // AUTH_DEMO: the simulated sign-in, in a binary built with authdemo
}

type variable struct{ name, value string }

func (s Settings) providerVariables() []variable {
	return []variable{
		{ProviderEnv, s.Provider},
		{IssuerEnv, s.Issuer},
		{AudienceEnv, s.Audience},
		{AdminRoleEnv, s.AdminRole},
		{RedirectURLEnv, s.RedirectURL},
		{ClientSecretEnv, s.ClientSecret},
		{CookieSecretEnv, s.CookieSecret},
		{CookieSecretFileEnv, s.CookieSecretFile},
	}
}

// validate checks the settings of a sign-in through a provider.
func (s Settings) validate() error {
	required := []variable{
		{ProviderEnv, s.Provider},
		{IssuerEnv, s.Issuer},
		{AudienceEnv, s.Audience},
		{RedirectURLEnv, s.RedirectURL},
		{ClientSecretEnv, s.ClientSecret},
		{CookieSecretEnv + " or " + CookieSecretFileEnv, s.CookieSecret + s.CookieSecretFile},
	}
	var missing []string
	for _, v := range required {
		if v.value == "" {
			missing = append(missing, v.name)
		}
	}
	switch {
	case len(missing) > 0:
		return fmt.Errorf("missing %s", strings.Join(missing, ", "))
	case s.CookieSecret != "" && s.CookieSecretFile != "":
		return errors.New(CookieSecretEnv + " and " + CookieSecretFileEnv + " are exclusive: set one")
	case s.CookieSecret != "" && len(s.CookieSecret) < minimumSecretLength:
		return fmt.Errorf("%s must be at least %d bytes", CookieSecretEnv, minimumSecretLength)
	}
	return nil
}

// originOf reduces an address to its scheme and host, the only part read of the redirect URL.
func originOf(variableName, address string) (*url.URL, error) {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%s must be an absolute http or https URL", variableName)
	}
	return &url.URL{Scheme: parsed.Scheme, Host: parsed.Host}, nil
}

// PublicOrigin is the scheme and host the instance is reached at, "" when the settings say none.
func PublicOrigin(s Settings) string {
	origin, err := originOf(RedirectURLEnv, s.RedirectURL)
	if err != nil {
		return ""
	}
	return origin.String()
}

// checkProvider refuses what could not work whatever the provider answers, and reads the secret
// sealing the cookie.
func (s Settings) checkProvider(issuer *url.URL) (provider.Provider, []byte, error) {
	kind, err := provider.Parse(s.Provider)
	if err != nil {
		return kind, nil, fmt.Errorf("set up the provider: %w", err)
	}
	if issuer.Scheme != "https" && !IsLoopback(issuer.Hostname()) {
		return kind, nil, fmt.Errorf("set up the provider: %s must be https, but on a loopback address", IssuerEnv)
	}
	secret, err := s.cookieSecret()
	return kind, secret, err
}

// cookieSecret is the secret given, or that of the file named, less its last line ending.
func (s Settings) cookieSecret() ([]byte, error) {
	if s.CookieSecretFile == "" {
		return []byte(s.CookieSecret), nil
	}
	content, err := os.ReadFile(s.CookieSecretFile)
	if err != nil {
		return nil, fmt.Errorf("set up the provider: %s: %w", CookieSecretFileEnv, err)
	}
	secret := bytes.TrimSuffix(bytes.TrimSuffix(content, []byte("\n")), []byte("\r"))
	if len(secret) < minimumSecretLength {
		return nil, fmt.Errorf("set up the provider: %s must hold at least %d bytes", CookieSecretFileEnv,
			minimumSecretLength)
	}
	return secret, nil
}

// AdminRoleOf is the administrator's role at the provider, "admin" when the settings name none.
func AdminRoleOf(s Settings) string {
	return s.adminRole()
}

func (s Settings) adminRole() string {
	return cmp.Or(s.AdminRole, string(types.RoleAdmin))
}
