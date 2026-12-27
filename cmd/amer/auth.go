package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/auth"
)

// authFlags declares the sign-in's flags; the secrets and the address come from the environment only.
func authFlags(flags *flag.FlagSet, settings *amer.Auth) error {
	demo, err := envDemo()
	if err != nil {
		return err
	}
	settings.RedirectURL = os.Getenv(auth.RedirectURLEnv)
	settings.ClientSecret = os.Getenv(auth.ClientSecretEnv)
	settings.CookieSecret = os.Getenv(auth.CookieSecretEnv)
	settings.CookieSecretFile = os.Getenv(auth.CookieSecretFileEnv)
	flags.StringVar(&settings.Provider, "auth-provider", os.Getenv(auth.ProviderEnv), "Sign-in provider, pocketid or zitadel (AUTH_PROVIDER)")
	flags.StringVar(&settings.Issuer, "auth-issuer", os.Getenv(auth.IssuerEnv), "The provider's address (AUTH_ISSUER)")
	flags.StringVar(&settings.Audience, "auth-audience", os.Getenv(auth.AudienceEnv), "Client id of this instance at the provider (AUTH_AUDIENCE)")
	flags.StringVar(&settings.AdminRole, "auth-admin-role", os.Getenv(auth.AdminRoleEnv), "The administrator's role there (AUTH_ADMIN_ROLE; default \"admin\")")
	flags.BoolVar(&settings.Demo, "auth-demo", demo, "Simulate the sign-in, for development (AUTH_DEMO)")
	return nil
}

func envDemo() (bool, error) {
	value := os.Getenv(auth.DemoEnv)
	if value == "" {
		return false, nil
	}
	demo, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s=%q: expected true or false", auth.DemoEnv, value)
	}
	return demo, nil
}
