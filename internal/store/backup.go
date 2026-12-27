package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	backupDir    = "backups"
	backupsKept  = 5
	backupLayout = "20060102T150405.000000000Z"
)

var backupName = regexp.MustCompile(`^before-migration-\d+-(\d{8}T\d{6}\.\d{9}Z)\.db$`)

// backup copies the database and returns the path of the copy.
func backup(ctx context.Context, conn *sql.Conn, dir string, version int) (string, error) {
	target := filepath.Join(dir, backupDir)
	if err := os.MkdirAll(target, 0o700); err != nil {
		return "", fmt.Errorf("create the backup directory: %w", err)
	}
	name := fmt.Sprintf("before-migration-%d-%s.db", version, time.Now().UTC().Format(backupLayout))
	copied := filepath.Join(target, name)
	if _, err := conn.ExecContext(ctx, "VACUUM INTO ?", copied); err != nil {
		return "", fmt.Errorf("back up the database: %w", err)
	}
	return copied, pruneBackups(target)
}

func pruneBackups(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("list the backups: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && backupName.MatchString(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(backupName.FindStringSubmatch(a)[1], backupName.FindStringSubmatch(b)[1])
	})
	for _, name := range names[:max(0, len(names)-backupsKept)] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("remove an old backup: %w", err)
		}
	}
	return nil
}
