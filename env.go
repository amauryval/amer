package amer

import (
	"cmp"
	"fmt"
	"os"

	"github.com/amauryval/amer/internal/env"
)

// OptionsFromEnv reads the options from the variables the ready binary takes, the sign-in and the
// archives included, with its defaults but for the data directory, "data" where the program is
// started. An error says what is wrong.
func OptionsFromEnv() (Options, error) {
	options := Options{
		WorkDir:        cmp.Or(os.Getenv(env.WorkDir), env.DefaultWorkDir),
		Host:           env.HostAsked(),
		TrustedProxies: env.List(os.Getenv(env.TrustedProxy)),
		BasePath:       os.Getenv(env.BasePath),
	}
	var err error
	if options.Port, err = env.PortAsked(); err != nil {
		return Options{}, err
	}
	if options.Demo, err = env.Bool(env.Demo); err != nil {
		return Options{}, err
	}
	if options.Auth, err = AuthFromEnv(); err != nil {
		return Options{}, err
	}
	if options.Archives, err = ArchivesFromEnv(); err != nil {
		return Options{}, err
	}
	if options.Front, err = env.Directory(env.FrontDir, os.Getenv(env.FrontDir)); err != nil {
		return Options{}, err
	}
	if err := options.migrationsFromEnv(); err != nil {
		return Options{}, err
	}
	return options, nil
}

// migrationsFromEnv reads the directory of the migrations, which must be there unless it is written.
func (o *Options) migrationsFromEnv() error {
	directory := os.Getenv(env.MigrationsDir)
	write, err := env.Bool(env.WriteMigrations)
	switch {
	case err != nil:
		return err
	case write && directory == "":
		return fmt.Errorf("%s needs %s", env.WriteMigrations, env.MigrationsDir)
	case write:
		o.WriteMigrations = directory
		return nil
	}
	o.Migrations, err = env.Directory(env.MigrationsDir, directory)
	return err
}
