// Package boot starts what every binary of Amer starts the same way: the logger, the configuration,
// the modules, and the optional sign-in.
package boot

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"

	"github.com/MyAppLibs/go-pkg/auth"
	"github.com/MyAppLibs/go-pkg/config"
	"github.com/MyAppLibs/go-pkg/logger"
	"github.com/MyAppLibs/go-pkg/starter"
)

// Modules installs the logger, validates cfg and builds the modules from their parsed flags.
func Modules(cfg config.Config, moduleFlags []starter.ModuleFlags) ([]starter.Module, error) {
	if err := logger.Install(os.Getenv("LOG_LEVEL")); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return starter.BuildModules(cfg.WorkDir, moduleFlags...)
}

const openAdminEnv = "OPEN_ADMIN"

// AuthFlags holds the flags of the sign-in and of the accepted open administration.
type AuthFlags struct {
	*auth.Flags
	openAdmin *bool
}

// RegisterAuth declares the flags of the sign-in and -open-admin on the command line.
func RegisterAuth() AuthFlags {
	return AuthFlags{
		Flags:     auth.Register(),
		openAdmin: flag.Bool("open-admin", config.EnvBool(openAdminEnv, false), "Accept an administration open to anyone on a non-loopback host, without sign-in"),
	}
}

// Auth hosts the sign-in, with no guest level, when configured. Without it, host must be loopback
// unless the open administration is accepted.
func Auth(ctx context.Context, app *starter.AppStarter, flags AuthFlags, host string) error {
	if !flags.Enabled() {
		return checkOpenAdmin(host, *flags.openAdmin)
	}
	authApp, err := flags.New(ctx, slog.Default())
	if err != nil {
		return fmt.Errorf("setup auth: %w", err)
	}
	app.WithAdminOnlyAuth(authApp)

	return nil
}

func checkOpenAdmin(host string, accepted bool) error {
	if isLoopback(host) {
		return nil
	}
	if !accepted {
		return fmt.Errorf("no sign-in on the non-loopback host %q: configure it with -auth-provider (AUTH_PROVIDER) or accept an open administration with -open-admin (OPEN_ADMIN)", host)
	}
	slog.Warn("No sign-in: anyone who reaches the port administers the application", "host", host)

	return nil
}

func isLoopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

// Exit logs err and ends the process with a failure status when err is set.
func Exit(err error) {
	if err != nil {
		slog.Error("amer", "err", err)
		os.Exit(1)
	}
}
