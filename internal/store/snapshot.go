package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"uuid"

	"github.com/amauryval/amer/internal/schema"
)

// Snapshot copies the database into path, which must not exist, without holding up the writer.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	if s.isClosing() {
		return ErrClosed
	}
	return snapshotFile(ctx, s.path, path)
}

// SnapshotDatabase copies into path the database of a work directory no store is open on,
// fs.ErrNotExist when it has none.
func SnapshotDatabase(ctx context.Context, dir, path string) error {
	source := filepath.Join(dir, DatabaseFile)
	if _, err := os.Stat(source); err != nil {
		return fmt.Errorf("find the database: %w", err)
	}
	return snapshotFile(ctx, source, path)
}

func snapshotFile(ctx context.Context, source, target string) (err error) {
	db, err := openDB(source, url.Values{busyParam: {busyTimeout}})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", target); err != nil {
		return fmt.Errorf("copy the database: %w", err)
	}
	return nil
}

// Content is a content the files of a database name.
type Content struct {
	ID, Digest string
	Size       int64
}

// Inspection is what a copy of a database says of itself.
type Inspection struct {
	SchemaVersion int
	Contents      []Content
	// Unknown reports a file of a component applied there and absent from the series.
	Unknown bool
}

// Inspect reads a copy of a database without changing it.
func Inspect(ctx context.Context, path string, series []Series) (found Inspection, err error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return found, err
	}
	db, err := openDB(path, url.Values{"mode": {"ro"}, busyParam: {busyTimeout}})
	if err != nil {
		return found, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	if found.SchemaVersion, err = readSchemaVersion(ctx, db); err != nil {
		return found, err
	}
	if found.Unknown, err = unknownFiles(ctx, db, series); err != nil {
		return found, err
	}
	found.Contents, err = readContents(ctx, db)
	return found, err
}

func unknownFiles(ctx context.Context, db querier, series []Series) (bool, error) {
	done, err := readApplied(ctx, db)
	if err != nil {
		return false, err
	}
	available, err := availableFiles(series)
	if err != nil {
		return false, err
	}
	for _, file := range done {
		if !available[file.key()] {
			return true, nil
		}
	}
	return false, nil
}

func readContents(ctx context.Context, db *sql.DB) (contents []Content, err error) {
	rows, err := db.QueryContext(ctx, "SELECT content, digest, size FROM "+quote(schema.FilesTable)+
		" WHERE content IS NOT NULL ORDER BY content")
	if err != nil {
		return nil, fmt.Errorf("read the contents named: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var content Content
		if err := rows.Scan(&content.ID, &content.Digest, &content.Size); err != nil {
			return nil, fmt.Errorf("read a content named: %w", err)
		}
		contents = append(contents, content)
	}
	return contents, rows.Err()
}

// Verify checks the integrity of the database and its foreign keys.
func (s *Store) Verify(ctx context.Context) error {
	found, err := readStrings(ctx, s.readers, "PRAGMA integrity_check")
	if err != nil {
		return fmt.Errorf("check the integrity: %w", err)
	}
	if len(found) != 1 || found[0] != "ok" {
		return fmt.Errorf("integrity: %q", found)
	}
	broken, err := readStrings(ctx, s.readers, `SELECT "table" FROM pragma_foreign_key_check LIMIT 10`)
	if err != nil {
		return fmt.Errorf("check the foreign keys: %w", err)
	}
	if len(broken) > 0 {
		return fmt.Errorf("foreign keys broken in %q", broken)
	}
	return nil
}

// NewEpoch gives the database another epoch, its former clients having to read it all again.
func (s *Store) NewEpoch(ctx context.Context) error {
	return s.Write(ctx, func(tx *Tx) error {
		_, err := tx.exec("UPDATE _meta SET value = ? WHERE key = ?", uuid.NewV7().String(), metaEpoch)
		return err
	})
}

func availableFiles(series []Series) (map[migrationKey]bool, error) {
	available := map[migrationKey]bool{}
	for _, s := range series {
		files, err := readSeries(s)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			available[file.key()] = true
		}
	}
	return available, nil
}
