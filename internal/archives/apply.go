package archives

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/store"
)

// Apply carries out a committed restore, however far a former one went, and removes what an
// abandoned one left. The work directory is locked and no store is open on it.
func Apply(workDir string) error {
	if err := os.RemoveAll(filepath.Join(workDir, stagingDir)); err != nil {
		return fmt.Errorf("remove an abandoned restore: %w", err)
	}
	replaced := filepath.Join(workDir, replacedDir)
	if _, err := os.Stat(replaced); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("find the restore to finish: %w", err)
	}
	if err := putDatabase(workDir, replaced); err != nil {
		return err
	}
	if err := putContents(workDir, replaced); err != nil {
		return err
	}
	err := errors.Join(os.RemoveAll(filepath.Join(workDir, files.CacheDirectory)), os.RemoveAll(replaced))
	if err != nil {
		return fmt.Errorf("end the restore: %w", err)
	}
	return disk.SyncDirectory(workDir)
}

// putDatabase replaces the database while the restored one is still aside: once moved, the log beside
// it is its own.
func putDatabase(workDir, replaced string) error {
	staged := filepath.Join(replaced, store.DatabaseFile)
	if _, err := os.Stat(staged); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("find the database restored: %w", err)
	}
	database := filepath.Join(workDir, store.DatabaseFile)
	if err := errors.Join(removeIfThere(database+"-wal"), removeIfThere(database+"-shm")); err != nil {
		return err
	}
	if err := disk.SyncDirectory(workDir); err != nil {
		return err
	}
	if err := os.Rename(staged, database); err != nil {
		return fmt.Errorf("replace the database: %w", err)
	}
	return disk.SyncDirectory(workDir)
}

func putContents(workDir, replaced string) error {
	staged := filepath.Join(replaced, contentsFolder)
	if _, err := os.Stat(staged); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("find the files restored: %w", err)
	}
	target := filepath.Join(workDir, files.Directory)
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("remove the files: %w", err)
	}
	if err := os.Rename(staged, target); err != nil {
		return fmt.Errorf("replace the files: %w", err)
	}
	return errors.Join(disk.SyncDirectory(replaced), disk.SyncDirectory(workDir))
}
