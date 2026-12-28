// Command example is a project built over Amer: it adds one component of its own.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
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
	options, err := envOptions()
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

func envOptions() (amer.Options, error) {
	port, err := strconv.Atoi(cmp.Or(os.Getenv("PORT"), "3000"))
	if err != nil {
		return amer.Options{}, fmt.Errorf("PORT: %w", err)
	}
	auth, err := amer.AuthFromEnv()
	if err != nil {
		return amer.Options{}, err
	}
	return amer.Options{WorkDir: cmp.Or(os.Getenv("WORK_DIR"), "data"), Port: port, Auth: auth}, nil
}
