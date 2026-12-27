package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

const logLevelEnv = "LOG_LEVEL"

func installLogger(output io.Writer) error {
	levels := map[string]slog.Level{
		"":      slog.LevelInfo,
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
	}
	level, ok := levels[os.Getenv(logLevelEnv)]
	if !ok {
		return fmt.Errorf("%s=%q: expected debug, info, warn or error", logLevelEnv, os.Getenv(logLevelEnv))
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(output, &slog.HandlerOptions{Level: level})))
	return nil
}
