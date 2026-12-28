package main

import (
	"flag"

	"github.com/amauryval/amer"
)

// authFlags declares the sign-in's flags; the secrets and the address come from the environment only.
func authFlags(flags *flag.FlagSet, settings *amer.Auth) error {
	env, err := amer.AuthFromEnv()
	if err != nil {
		return err
	}
	*settings = env
	flags.StringVar(&settings.Provider, "auth-provider", env.Provider, "Sign-in provider, pocketid or zitadel (AUTH_PROVIDER)")
	flags.StringVar(&settings.Issuer, "auth-issuer", env.Issuer, "The provider's address (AUTH_ISSUER)")
	flags.StringVar(&settings.Audience, "auth-audience", env.Audience, "Client id of this instance at the provider (AUTH_AUDIENCE)")
	flags.StringVar(&settings.AdminRole, "auth-admin-role", env.AdminRole, "The administrator's role there (AUTH_ADMIN_ROLE; default \"admin\")")
	flags.BoolVar(&settings.Demo, "auth-demo", env.Demo, "Simulate the sign-in, for development (AUTH_DEMO)")
	return nil
}
