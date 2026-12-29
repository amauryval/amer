// Command amer is the ready binary: serve runs an instance, gen writes the TypeScript client of its tables,
// archives lists the archives and restore brings one back.
//
//	@title			Amer API
//	@version		1
//	@description	The routes of an instance. x-access names who may call an operation: public, admin, or rules where the schema decides.
//	@BasePath		/api
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	// The image holds no time zones: without them TZ, which the hour of the archive follows, is ignored.
	_ "time/tzdata"

	"github.com/amauryval/amer"
)

const (
	commandServe = "serve"
	commandGen   = "gen"

	commandArchives = "archives"
	commandRestore  = "restore"

	exitFailure = 1
	exitUsage   = 2

	usage = `usage: amer <command> [flags]

commands:
  serve              serve the API and the admin
  gen                write the TypeScript client of the tables and exit
  archives           list the archives and exit
  restore <archive>  replace the data by those of an archive, the instance being stopped

amer <command> -h lists its flags.
`
)

var errUsage = errors.New("usage")

func main() {
	os.Exit(exitCode(run(os.Args[1:], os.Stderr)))
}

func exitCode(err error) int {
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errUsage):
		return exitUsage
	default:
		slog.Error("amer failed", "error", err)
		return exitFailure
	}
}

func run(args []string, output io.Writer) error {
	command, err := parseCommand(args, output)
	if err != nil {
		return err
	}
	if err := installLogger(output); err != nil {
		return err
	}
	var options amer.Options
	var argument string
	var target genTarget
	if command == commandGen {
		options, target, err = parseGenOptions(args[1:], output)
	} else {
		options, argument, err = parseCommandOptions(command, args[1:], output)
	}
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	app := amer.New(options)
	switch command {
	case commandGen:
		return generate(ctx, app, target, os.Stdout)
	case commandArchives:
		return listArchives(ctx, app, os.Stdout)
	case commandRestore:
		return app.Restore(ctx, argument)
	default:
		return app.Run(ctx)
	}
}

// parseCommandOptions reads the flags of a command but gen; argument is what restore brings back.
func parseCommandOptions(command string, args []string, output io.Writer) (amer.Options, string, error) {
	switch command {
	case commandArchives:
		options, _, err := parseArchiveOptions(command, args, 0, output)
		return options, "", err
	case commandRestore:
		return parseArchiveOptions(command, args, 1, output)
	default:
		options, err := parseOptions(args, output)
		return options, "", err
	}
}

func parseCommand(args []string, output io.Writer) (string, error) {
	if len(args) > 0 {
		switch args[0] {
		case commandServe, commandGen, commandArchives, commandRestore:
			return args[0], nil
		case "-h", "-help", "--help":
			_, _ = fmt.Fprint(output, usage)
			return "", flag.ErrHelp
		}
	}
	_, _ = fmt.Fprint(output, usage)
	return "", errUsage
}
