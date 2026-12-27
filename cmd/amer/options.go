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
	openAdminEnv  = "OPEN_ADMIN"

	defaultWorkDir    = "data"
	defaultMigrations = "migrations"
	defaultHost       = "127.0.0.1"
	defaultPort       = 3000
)

func parseOptions(command string, args []string, output io.Writer) (amer.Options, error) {
	var options amer.Options
	flags := flag.NewFlagSet("amer "+command, flag.ContinueOnError)
	flags.SetOutput(output)
	workDir := flags.String("workdir", os.Getenv(workDirEnv), "Data directory (WORK_DIR; default \"data\" beside the executable)")
	migrations := flags.String("migrations", os.Getenv(migrationsEnv), "Migrations directory (MIGRATIONS_DIR; default \"migrations\")")
	if command == commandServe {
		if err := serveFlags(flags, &options); err != nil {
			return options, err
		}
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return options, err
		}
		return options, errUsage
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(output, "unexpected argument %q\n", flags.Arg(0))
		return options, errUsage
	}

	var err error
	if options.WorkDir, err = workDirectory(*workDir); err != nil {
		return options, err
	}
	options.MigrationsDir, err = migrationsDirectory(*migrations)
	return options, err
}

func serveFlags(flags *flag.FlagSet, options *amer.Options) error {
	port, err := envPort()
	if err != nil {
		return err
	}
	openAdmin, err := envOpenAdmin()
	if err != nil {
		return err
	}
	host := cmp.Or(os.Getenv(hostEnv), defaultHost)
	flags.StringVar(&options.Host, "host", host, "Host to listen on (HOST)")
	flags.IntVar(&options.Port, "port", port, "Port to listen on (PORT)")
	flags.BoolVar(&options.OpenAdmin, "open-admin", openAdmin, "Accept an administration open to anyone, without sign-in (OPEN_ADMIN)")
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

func envOpenAdmin() (bool, error) {
	value := os.Getenv(openAdminEnv)
	if value == "" {
		return false, nil
	}
	accepted, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s=%q: expected true or false", openAdminEnv, value)
	}
	return accepted, nil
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
