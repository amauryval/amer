package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/amauryval/amer"
)

const (
	workDirEnv = "WORK_DIR"
	hostEnv    = "HOST"
	portEnv    = "PORT"

	maxFileSizeEnv  = "MAX_FILE_SIZE"
	maxFileSizeFlag = "max-file-size"

	defaultWorkDir = "data"
	defaultHost    = "127.0.0.1"
	defaultPort    = 3000

	defaultMaxFileSize = 50
)

// parseOptions reads the flags of serve.
func parseOptions(args []string, output io.Writer) (amer.Options, error) {
	var options amer.Options
	flags := newFlags(commandServe, output)
	workDir := workDirFlag(flags)
	if err := serveFlags(flags, &options); err != nil {
		return options, err
	}
	if err := parseFlags(flags, args, output); err != nil {
		return options, err
	}
	if options.MaxFileSize < 1 {
		_, _ = fmt.Fprintf(output, "-%s=%d: below 1\n", maxFileSizeFlag, options.MaxFileSize)
		return options, errUsage
	}
	var err error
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
	if err := parseArguments(flags, args, arguments, output); err != nil {
		return options, "", err
	}
	options.WorkDir, err = workDirectory(*workDir)
	return options, flags.Arg(0), err
}

// parseGenOptions reads the flags of gen: the data directory, and where to write, "" for the
// standard output.
func parseGenOptions(args []string, output io.Writer) (amer.Options, string, error) {
	var options amer.Options
	flags := newFlags(commandGen, output)
	workDir := workDirFlag(flags)
	out := flags.String("out", "", "File to write (default the standard output)")
	if err := parseFlags(flags, args, output); err != nil {
		return options, "", err
	}
	var err error
	options.WorkDir, err = workDirectory(*workDir)
	return options, *out, err
}

func newFlags(command string, output io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet("amer "+command, flag.ContinueOnError)
	flags.SetOutput(output)
	return flags
}

func workDirFlag(flags *flag.FlagSet) *string {
	return flags.String("workdir", os.Getenv(workDirEnv), "Data directory (WORK_DIR; default \"data\" beside the executable)")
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
	port, err := envPort()
	if err != nil {
		return err
	}
	maxFileSize, err := envMaxFileSize()
	if err != nil {
		return err
	}
	if err := authFlags(flags, &options.Auth); err != nil {
		return err
	}
	if options.Archives, err = amer.ArchivesFromEnv(); err != nil {
		return err
	}
	flags.StringVar(&options.Archives.At, "archive-at", options.Archives.At,
		"Hour of the archive of the night, in the server's time (ARCHIVE_AT)")
	host := cmp.Or(os.Getenv(hostEnv), defaultHost)
	flags.StringVar(&options.Host, "host", host, "Host to listen on (HOST)")
	flags.IntVar(&options.Port, "port", port, "Port to listen on (PORT)")
	flags.IntVar(&options.MaxFileSize, maxFileSizeFlag, maxFileSize, "Largest file sent, in MiB (MAX_FILE_SIZE)")
	return nil
}

func envMaxFileSize() (int, error) {
	value := os.Getenv(maxFileSizeEnv)
	if value == "" {
		return defaultMaxFileSize, nil
	}
	size, err := strconv.Atoi(value)
	if err != nil || size < 1 {
		return 0, fmt.Errorf("%s=%q: not a size in MiB, 1 at least", maxFileSizeEnv, value)
	}
	return size, nil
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
