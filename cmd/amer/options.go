package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/env"
)

// parseOptions reads the flags of serve.
func parseOptions(args []string, output io.Writer) (amer.Options, error) {
	var options amer.Options
	flags := newFlags(commandServe, output)
	workDir := workDirFlag(flags)
	basePathFlag(flags, &options)
	if err := serveFlags(flags, &options); err != nil {
		return options, err
	}
	proxies := flags.String("trusted-proxy", os.Getenv(env.TrustedProxy),
		"Addresses or ranges of the proxies in front, separated by commas (TRUSTED_PROXY)")
	front := flags.String("front", os.Getenv(env.FrontDir), "Directory of the built front served at the root (FRONT_DIR)")
	migrations, err := migrationFlags(flags)
	if err != nil {
		return options, err
	}
	if err := parseFlags(flags, args, output); err != nil {
		return options, err
	}
	if err := migrations.apply(&options, output); err != nil {
		return options, err
	}
	if options.Demo && migrations.directory != "" {
		_, _ = fmt.Fprintln(output, "-demo cannot be given with -migrations")
		return options, errUsage
	}
	options.TrustedProxies = env.List(*proxies)
	if options.Front, err = env.Directory(env.FrontDir, *front); err != nil {
		return options, err
	}
	options.WorkDir, err = workDirectory(*workDir)
	return options, err
}

// parseArchiveOptions reads the flags of archives and restore, then their arguments.
func parseArchiveOptions(command string, args []string, arguments int, output io.Writer) (
	amer.Options, string, error,
) {
	var options amer.Options
	flags := newFlags(command, output)
	workDir := workDirFlag(flags)
	var err error
	if options.Archives, err = amer.ArchivesFromEnv(); err != nil {
		return options, "", err
	}
	var migrations *migrationSettings
	if command == commandRestore {
		if migrations, err = migrationFlags(flags); err != nil {
			return options, "", err
		}
	}
	if err := parseArguments(flags, args, arguments, output); err != nil {
		return options, "", err
	}
	if migrations != nil {
		if err := migrations.apply(&options, output); err != nil {
			return options, "", err
		}
	}
	options.WorkDir, err = workDirectory(*workDir)
	return options, flags.Arg(0), err
}

// parseGenOptions reads the flags of gen: the data directory or the migrations, and what to write
// where.
func parseGenOptions(args []string, output io.Writer) (amer.Options, genTarget, error) {
	var options amer.Options
	var target genTarget
	flags := newFlags(commandGen, output)
	workDir := workDirFlag(flags)
	basePathFlag(flags, &options)
	flags.StringVar(&target.out, "out", "", "File to write (default the standard output)")
	flags.StringVar(&target.api, "api", "", "API or version: v1, shop or shop/v1 (default /api, under no version)")
	migrations := &migrationSettings{}
	migrations.directoryFlag(flags)
	if err := parseFlags(flags, args, output); err != nil {
		return options, target, err
	}
	if err := migrations.apply(&options, output); err != nil {
		return options, target, err
	}
	var err error
	options.WorkDir, err = workDirectory(*workDir)
	return options, target, err
}

func newFlags(command string, output io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet("amer "+command, flag.ContinueOnError)
	flags.SetOutput(output)
	return flags
}

func workDirFlag(flags *flag.FlagSet) *string {
	return flags.String("workdir", os.Getenv(env.WorkDir), "Data directory (WORK_DIR; default \"data\" beside the executable)")
}

func basePathFlag(flags *flag.FlagSet, options *amer.Options) {
	flags.StringVar(&options.BasePath, "base-path", os.Getenv(env.BasePath),
		"Prefix of the addresses of Amer, as /amer (BASE_PATH; default none)")
}

// parseFlags takes flags alone, a mistake being of usage.
func parseFlags(flags *flag.FlagSet, args []string, output io.Writer) error {
	return parseArguments(flags, args, 0, output)
}

// parseArguments takes flags, then as many arguments as said.
func parseArguments(flags *flag.FlagSet, args []string, arguments int, output io.Writer) error {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return errUsage
	}
	if flags.NArg() > arguments {
		_, _ = fmt.Fprintf(output, "unexpected argument %q\n", flags.Arg(arguments))
		return errUsage
	}
	if flags.NArg() < arguments {
		_, _ = fmt.Fprintf(output, "%s: an argument is missing\n", flags.Name())
		return errUsage
	}
	return nil
}

func serveFlags(flags *flag.FlagSet, options *amer.Options) error {
	port, err := env.PortAsked()
	if err != nil {
		return err
	}
	if err := authFlags(flags, &options.Auth); err != nil {
		return err
	}
	if options.Archives, err = amer.ArchivesFromEnv(); err != nil {
		return err
	}
	demo, err := env.Bool(env.Demo)
	if err != nil {
		return err
	}
	flags.BoolVar(&options.Demo, "demo", demo, "Load the demonstration on an instance without tables (DEMO)")
	flags.StringVar(&options.Host, "host", env.HostAsked(), "Host to listen on (HOST)")
	flags.IntVar(&options.Port, "port", port, "Port to listen on (PORT)")
	return nil
}

func workDirectory(named string) (string, error) {
	if named != "" {
		return named, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate the executable: %w", err)
	}
	return filepath.Join(filepath.Dir(executable), env.DefaultWorkDir), nil
}
