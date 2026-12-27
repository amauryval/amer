package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
)

// currentSeries returns the series to read, the project's from its directory when it has one. An
// absent directory is an empty series.
func (s *Store) currentSeries() ([]Series, error) {
	if s.dir == "" {
		return s.series, nil
	}
	series := slices.DeleteFunc(slices.Clone(s.series), func(s Series) bool { return s.Component == "" })
	project := Series{Files: os.DirFS(s.dir)}
	_, err := os.Stat(s.dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		project.Files = nil
	case err != nil:
		return nil, fmt.Errorf("migrations directory: %w", err)
	}
	return append(series, project), nil
}

// MigrationFile returns the name and content of one migration of the project.
func (s *Store) MigrationFile(number int) (string, []byte, error) {
	series, err := s.currentSeries()
	if err != nil {
		return "", nil, err
	}
	for _, project := range series {
		if project.Component != "" {
			continue
		}
		all, err := readSeries(project)
		if err != nil {
			return "", nil, err
		}
		for _, m := range all {
			if m.number == number {
				return fileName(m.number, m.title), []byte(m.script), nil
			}
		}
	}
	return "", nil, ErrNotFound
}

// Why the schema cannot change here.
const (
	readOnlyNoDirectory = "no_directory"
	readOnlyNotWritable = "not_writable"
)

// readOnly tells why no migration can be written, "" when one can, the directory made if need be.
func (s *Store) readOnly() string {
	if s.dir == "" {
		return readOnlyNoDirectory
	}
	probe, err := os.CreateTemp(existingAncestor(s.dir), ".amer-*")
	if err != nil || errors.Join(probe.Close(), os.Remove(probe.Name())) != nil {
		return readOnlyNotWritable
	}
	return ""
}

// existingAncestor is the directory itself, or the nearest one above it that exists.
func existingAncestor(dir string) string {
	dir = filepath.Clean(dir)
	for {
		_, err := os.Stat(dir)
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(dir) == dir {
			return dir
		}
		dir = filepath.Dir(dir)
	}
}

// syncDirectories makes durable the entries of dir and of those above it, up to last. Windows
// syncs no directory.
func syncDirectories(dir, last string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	for dir = filepath.Clean(dir); ; dir = filepath.Dir(dir) {
		opened, err := os.Open(dir)
		if err != nil {
			return err
		}
		if err := errors.Join(opened.Sync(), opened.Close()); err != nil {
			return err
		}
		if dir == last || filepath.Dir(dir) == dir {
			return nil
		}
	}
}

// writeMigration puts a file in the directory whole or not at all.
func writeMigration(dir, name, content string) (err error) {
	existing := existingAncestor(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create the migrations directory: %w", err)
	}
	file, err := os.CreateTemp(dir, ".amer-*.tmp")
	if err != nil {
		return fmt.Errorf("write the migration: %w", err)
	}
	defer func() {
		if removed := os.Remove(file.Name()); err != nil && !errors.Is(removed, fs.ErrNotExist) {
			err = errors.Join(err, removed)
		}
	}()
	_, err = file.WriteString(content)
	err = errors.Join(err, file.Chmod(0o644), file.Sync(), file.Close())
	written := filepath.Join(dir, name)
	if err == nil {
		err = os.Rename(file.Name(), written)
	}
	if err == nil {
		if err = syncDirectories(dir, existing); err != nil {
			return errors.Join(fmt.Errorf("write the migration: %w", err), os.Remove(written))
		}
	}
	if err != nil {
		return fmt.Errorf("write the migration: %w", err)
	}
	return nil
}
