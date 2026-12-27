package boot

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const refusalFormat = "no sign-in on the non-loopback host %q: configure it with -auth-provider (AUTH_PROVIDER) or accept an open administration with -open-admin (OPEN_ADMIN)"

var authEnvNames = []string{
	"AUTH_DEMO", "AUTH_PROVIDER", "AUTH_ISSUER", "AUTH_AUDIENCE", "AUTH_ADMIN_ROLE", "AUTH_GUEST_ROLE",
	"AUTH_REDIRECT_URL", "AUTH_COOKIE_SECRET", "AUTH_COOKIE_SECRET_FILE", "AUTH_CLIENT_SECRET", "OPEN_ADMIN",
}

func setupAuthFlags(t *testing.T, env map[string]string, args ...string) AuthFlags {
	t.Helper()
	commandLine := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet(t.Name(), flag.ContinueOnError)
	t.Cleanup(func() { flag.CommandLine = commandLine })
	for _, name := range authEnvNames {
		t.Setenv(name, "")
	}
	for name, value := range env {
		t.Setenv(name, value)
	}
	flags := RegisterAuth()
	require.NoError(t, flag.CommandLine.Parse(args))

	return flags
}

func setupLogBuffer(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return &buf
}

func Test_RegisterAuth(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		args []string
		want bool
	}{
		{name: "Open administration is off by default"},
		{name: "OPEN_ADMIN=true turns it on", env: map[string]string{"OPEN_ADMIN": "true"}, want: true},
		{name: "-open-admin turns it on", args: []string{"-open-admin"}, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			flags := setupAuthFlags(t, c.env, c.args...)

			assert.Equal(t, c.want, *flags.openAdmin)
		})
	}
}

func Test_Auth(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		host        string
		refused     bool
		wantWarning bool
	}{
		{name: "Localhost is served without open-admin", host: "localhost"},
		{name: "IPv4 loopback is served without open-admin", host: "127.0.0.1"},
		{name: "Other IPv4 loopback address is served without open-admin", host: "127.0.0.2"},
		{name: "IPv6 loopback is served without open-admin", host: "::1"},
		{name: "Empty host is refused without open-admin", host: "", refused: true},
		{name: "Unspecified IPv4 address is refused without open-admin", host: "0.0.0.0", refused: true},
		{name: "Unspecified IPv6 address is refused without open-admin", host: "::", refused: true},
		{name: "Private address is refused without open-admin", host: "192.168.1.10", refused: true},
		{name: "Domain name is refused without open-admin", host: "amer.example.com", refused: true},
		{name: "Unspecified IPv4 address is served with open-admin and warned", args: []string{"-open-admin"}, host: "0.0.0.0", wantWarning: true},
		{name: "Unspecified IPv6 address is served with open-admin and warned", args: []string{"-open-admin"}, host: "::", wantWarning: true},
		{name: "Private address is served with open-admin and warned", args: []string{"-open-admin"}, host: "192.168.1.10", wantWarning: true},
		{name: "Domain name is served with open-admin and warned", args: []string{"-open-admin"}, host: "amer.example.com", wantWarning: true},
		{name: "Empty host is served with open-admin and warned", args: []string{"-open-admin"}, host: "", wantWarning: true},
		{name: "Localhost is served with open-admin without warning", args: []string{"-open-admin"}, host: "localhost"},
		{name: "IPv4 loopback is served with open-admin without warning", args: []string{"-open-admin"}, host: "127.0.0.1"},
		{name: "Other IPv4 loopback address is served with open-admin without warning", args: []string{"-open-admin"}, host: "127.0.0.2"},
		{name: "IPv6 loopback is served with open-admin without warning", args: []string{"-open-admin"}, host: "::1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			flags := setupAuthFlags(t, nil, c.args...)
			logs := setupLogBuffer(t)

			err := Auth(context.Background(), nil, flags, c.host)

			if c.refused {
				require.EqualError(t, err, fmt.Sprintf(refusalFormat, c.host))
			} else {
				require.NoError(t, err)
			}
			if c.wantWarning {
				assert.Equal(t, 1, strings.Count(logs.String(), "level=WARN"))
				assert.Contains(t, logs.String(), "No sign-in: anyone who reaches the port administers the application")
				assert.Contains(t, logs.String(), "host="+c.host)
			} else {
				assert.Empty(t, logs.String())
			}
		})
	}
}

func Test_Auth_SignInSetupFailure(t *testing.T) {
	flags := setupAuthFlags(t, map[string]string{"AUTH_PROVIDER": "nope"})

	err := Auth(context.Background(), nil, flags, "0.0.0.0")

	require.Error(t, err)
	assert.ErrorContains(t, err, "setup auth")
	assert.NotContains(t, err.Error(), "-open-admin")
}
