// Package env reads the variables an instance is started with, those of the sign-in and of the
// archives aside: their names, defaults and parsing, for the ready binary and for a project's.
package env

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// The variables.
const (
	WorkDir         = "WORK_DIR"
	Host            = "HOST"
	Port            = "PORT"
	TrustedProxy    = "TRUSTED_PROXY"
	BasePath        = "BASE_PATH"
	FrontDir        = "FRONT_DIR"
	MigrationsDir   = "MIGRATIONS_DIR"
	WriteMigrations = "WRITE_MIGRATIONS"
	Demo            = "DEMO"
)

// The defaults of those which have one.
const (
	DefaultWorkDir = "data"
	DefaultHost    = "127.0.0.1"
	defaultPort    = 3000
)

// HostAsked is the host to listen on.
func HostAsked() string {
	return cmp.Or(os.Getenv(Host), DefaultHost)
}

// PortAsked is the port to listen on.
func PortAsked() (int, error) {
	value := os.Getenv(Port)
	if value == "" {
		return defaultPort, nil
	}
	port, err := strconv.ParseUint(value, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("%s=%q: not a port", Port, value)
	}
	return int(port), nil
}

// Bool reads a boolean variable, false when unset.
func Bool(name string) (bool, error) {
	value := os.Getenv(name)
	if value == "" {
		return false, nil
	}
	read, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s=%q: not a boolean", name, value)
	}
	return read, nil
}

// List reads values separated by commas, the empty ones left out.
func List(text string) []string {
	var values []string
	for _, value := range strings.Split(text, ",") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}

// Directory opens a directory, which nothing read from it may leave; nil when none is named. It stays
// open as long as the process runs, and an error names the variable which gives it.
func Directory(variable, directory string) (fs.FS, error) {
	if directory == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("%s=%q: %w", variable, directory, err)
	}
	return root.FS(), nil
}
