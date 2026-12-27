package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/amauryval/amer"
)

const (
	workDirEnv    = "WORK_DIR"
	migrationsEnv = "MIGRATIONS_DIR"
	hostEnv       = "HOST"
	portEnv       = "PORT"

	defaultWorkDir    = "data"
	defaultMigrations = "migrations"
	defaultHost       = "127.0.0.1"
	defaultPort       = 3000
)

func parseOptions(command string, args []string, output io.Writer) (amer.Options, error) {
	var options amer.Options
	flags := newFlags(command, output)
	workDir := flags.String("workdir", os.Getenv(workDirEnv), "Data directory (WORK_DIR; default \"data\" beside the executable)")
	migrations := migrationsFlag(flags)
	if command == commandServe {
		if err := serveFlags(flags, &options); err != nil {
			return options, err
		}
	}
	if err := parseFlags(flags, args, output); err != nil {
		return options, err
	}

	var err error
	if options.WorkDir, err = workDirectory(*workDir); err != nil {
		return options, err
	}
	options.MigrationsDir, err = migrationsDirectory(*migrations)
	return options, err
}

// parseGenOptions reads the flags of gen: the migrations, and where to write, "" for the standard
// output.
func parseGenOptions(args []string, output io.Writer) (amer.Options, string, error) {
	var options amer.Options
	flags := newFlags(commandGen, output)
	migrations := migrationsFlag(flags)
	out := flags.String("out", "", "File to write (default the standard output)")
	if err := parseFlags(flags, args, output); err != nil {
		return options, "", err
	}
	var err error
	if options.MigrationsDir, err = migrationsDirectory(*migrations); err != nil {
		return options, "", err
	}
	// Without migrations the client would be empty, and written over the former one.
	if _, err := os.Stat(options.MigrationsDir); err != nil {
		return options, "", fmt.Errorf("migrations directory: %w", err)
	}
	return options, *out, nil
}

func newFlags(command string, output io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet("amer "+command, flag.ContinueOnError)
	flags.SetOutput(output)
	return flags
}

func migrationsFlag(flags *flag.FlagSet) *string {
	return flags.String("migrations", os.Getenv(migrationsEnv), "Migrations directory (MIGRATIONS_DIR; default \"migrations\")")
}

// parseFlags takes flags alone, a mistake being of usage.
func parseFlags(flags *flag.FlagSet, args []string, output io.Writer) error {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return errUsage
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(output, "unexpected argument %q\n", flags.Arg(0))
		return errUsage
	}
	return nil
}

func serveFlags(flags *flag.FlagSet, options *amer.Options) error {
	port, err := envPort()
	if err != nil {
		return err
	}
	if err := authFlags(flags, &options.Auth); err != nil {
		return err
	}
	host := cmp.Or(os.Getenv(hostEnv), defaultHost)
	flags.StringVar(&options.Host, "host", host, "Host to listen on (HOST)")
	flags.IntVar(&options.Port, "port", port, "Port to listen on (PORT)")
	return nil
}

func envPort() (int, error) {
	value := os.Getenv(portEnv)
	if value == "" {
		return defaultPort, nil
	}
	port, err := strconv.ParseUint(value, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("%s=%q: not a port", portEnv, value)
	}
	return int(port), nil
}

func workDirectory(named string) (string, error) {
	if named != "" {
		return named, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate the executable: %w", err)
	}
	return filepath.Join(filepath.Dir(executable), defaultWorkDir), nil
}

// migrationsDirectory returns the directory of the project's migrations, which may not exist yet.
func migrationsDirectory(named string) (string, error) {
	dir := cmp.Or(named, defaultMigrations)
	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if named != "" {
			slog.Warn("No migrations directory yet", "directory", dir)
		}
	case err != nil:
		return "", fmt.Errorf("migrations directory: %w", err)
	case !info.IsDir():
		return "", fmt.Errorf("migrations directory %q: not a directory", dir)
	}
	return dir, nil
}
