package auth

import (
	"fmt"
	"os"
	"strconv"
)

// FromEnv reads the settings from their variables, and fails on an AUTH_DEMO that is not a boolean.
func FromEnv() (Settings, error) {
	demo, err := envDemo()
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		Provider:         os.Getenv(ProviderEnv),
		Issuer:           os.Getenv(IssuerEnv),
		Audience:         os.Getenv(AudienceEnv),
		AdminRole:        os.Getenv(AdminRoleEnv),
		ClientSecret:     os.Getenv(ClientSecretEnv),
		RedirectURL:      os.Getenv(RedirectURLEnv),
		CookieSecret:     os.Getenv(CookieSecretEnv),
		CookieSecretFile: os.Getenv(CookieSecretFileEnv),
		Demo:             demo,
	}, nil
}

func envDemo() (bool, error) {
	value := os.Getenv(DemoEnv)
	if value == "" {
		return false, nil
	}
	demo, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s=%q: expected true or false", DemoEnv, value)
	}
	return demo, nil
}
