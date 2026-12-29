package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/env"
)

// migrationSettings are the flags of the project's migrations.
type migrationSettings struct {
	directory string
	write     bool
}

func migrationFlags(flags *flag.FlagSet) (*migrationSettings, error) {
	settings := &migrationSettings{}
	write, err := env.Bool(env.WriteMigrations)
	if err != nil {
		return nil, err
	}
	settings.directoryFlag(flags)
	flags.BoolVar(&settings.write, "write-migrations", write,
		"Write there the changes of the tables, for development (WRITE_MIGRATIONS)")
	return settings, nil
}

// directoryFlag declares the flag of the directory, the only one of a command writing none.
func (m *migrationSettings) directoryFlag(flags *flag.FlagSet) {
	flags.StringVar(&m.directory, "migrations", os.Getenv(env.MigrationsDir),
		"Directory of the project's migrations (MIGRATIONS_DIR)")
}

// apply gives the options the directory, which must be there unless it is written.
func (m *migrationSettings) apply(options *amer.Options, output io.Writer) error {
	switch {
	case m.write && m.directory == "":
		_, _ = fmt.Fprintln(output, "-write-migrations needs -migrations")
		return errUsage
	case m.write:
		options.WriteMigrations = m.directory
		return nil
	}
	files, err := env.Directory(env.MigrationsDir, m.directory)
	if err != nil {
		_, _ = fmt.Fprintln(output, err)
		return errUsage
	}
	options.Migrations = files
	return nil
}
