// Command amer is the ready binary: serve runs an instance, migrate applies its migrations, gen
// writes the TypeScript client of its tables.
//
//	@title			Amer API
//	@version		1
//	@description	The routes of an instance. x-access names who may call an operation: public or admin.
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

	"github.com/amauryval/amer"
)

const (
	commandServe   = "serve"
	commandMigrate = "migrate"
	commandGen     = "gen"

	exitFailure = 1
	exitUsage   = 2

	usage = `usage: amer <command> [flags]

commands:
  serve    serve the API and the admin
  migrate  apply the missing migrations and exit
  gen      write the TypeScript client of the tables and exit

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
	var out string
	if command == commandGen {
		options, out, err = parseGenOptions(args[1:], output)
	} else {
		options, err = parseOptions(command, args[1:], output)
	}
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	app := amer.New(options)
	switch command {
	case commandMigrate:
		return app.Migrate(ctx)
	case commandGen:
		return generate(ctx, app, out, os.Stdout)
	default:
		return app.Run(ctx)
	}
}

func parseCommand(args []string, output io.Writer) (string, error) {
	if len(args) > 0 {
		switch args[0] {
		case commandServe, commandMigrate, commandGen:
			return args[0], nil
		case "-h", "-help", "--help":
			_, _ = fmt.Fprint(output, usage)
			return "", flag.ErrHelp
		}
	}
	_, _ = fmt.Fprint(output, usage)
	return "", errUsage
}
