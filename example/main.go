// Command example is a project built over Amer: it adds one component of its own.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/amauryval/amer"
)

func main() {
	if err := run(); err != nil {
		slog.Error("example failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	options, err := amer.OptionsFromEnv()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return newApp(options).Run(ctx)
}

func newApp(options amer.Options) *amer.App {
	app := amer.New(options)
	app.Plug(sample())
	return app
}
