package disk

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir writes the files of one directory, created at the first file.
type Dir string

// Write puts a file of that name in place, whole or not at all.
func (d Dir) Write(name string, content []byte) error {
	return d.Replace(nil, name, content)
}

// Remove removes a file; one not there is no error.
func (d Dir) Remove(name string) error {
	err := os.Remove(d.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("remove %s: %w", name, err)
	}
	return SyncDirectory(string(d))
}

// Replace puts one file in place of others, never leaving both.
func (d Dir) Replace(removed []string, name string, content []byte) (err error) {
	if err := os.MkdirAll(string(d), 0o750); err != nil {
		return fmt.Errorf("create the directory: %w", err)
	}
	temporary, err := d.temporary(name, content)
	if err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(temporary)
		}
	}()
	for _, former := range removed {
		if err := d.Remove(former); err != nil {
			return err
		}
	}
	if err := os.Rename(temporary, d.path(name)); err != nil {
		return fmt.Errorf("name %s: %w", name, err)
	}
	return SyncDirectory(string(d))
}

// temporary writes the content beside, under a name no reader takes for the file.
func (d Dir) temporary(name string, content []byte) (path string, err error) {
	file, err := os.CreateTemp(string(d), name+".*.tmp")
	if err != nil {
		return "", err
	}
	_, err = file.Write(content)
	if err == nil {
		// Readable as any source file beside it.
		err = file.Chmod(0o644)
	}
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return file.Name(), nil
}

func (d Dir) path(name string) string {
	return filepath.Join(string(d), filepath.Base(name))
}
