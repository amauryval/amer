package disk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// SyncDirectory makes the names of a directory durable.
func SyncDirectory(path string) error {
	dir, err := os.Open(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("open %q: %w", path, err)
	}
	if err := errors.Join(dir.Sync(), dir.Close()); err != nil {
		return fmt.Errorf("sync %q: %w", path, err)
	}
	return nil
}
