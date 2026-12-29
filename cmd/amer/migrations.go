package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/amauryval/amer"
)

// migrationSettings are the flags of the project's migrations.
type migrationSettings struct {
	directory string
	write     bool
}

func migrationFlags(flags *flag.FlagSet) (*migrationSettings, error) {
	settings := &migrationSettings{}
	write, err := envBool(writeMigrationsEnv)
	if err != nil {
		return nil, err
	}
	flags.StringVar(&settings.directory, "migrations", os.Getenv(migrationsEnv),
		"Directory of the project's migrations (MIGRATIONS_DIR)")
	flags.BoolVar(&settings.write, "write-migrations", write,
		"Write there the changes of the tables, for development (WRITE_MIGRATIONS)")
	return settings, nil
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
	case m.directory == "":
		return nil
	}
	root, err := os.OpenRoot(m.directory)
	if err != nil {
		_, _ = fmt.Fprintf(output, "%s=%q: %v\n", migrationsEnv, m.directory, err)
		return errUsage
	}
	// It stays open as long as the process runs.
	options.Migrations = root.FS()
	return nil
}
