package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	busyParam      = "_busy_timeout"
	busyTimeout    = "5000"
	minReaders     = 4
	exportReaders  = 21 // held by the exports, as long as their files are received; opened on need
	sqliteRequired = "3.51.3"
)

// writerSettings are those a component file may change; the driver applies them at the opening.
var writerSettings = []string{
	"synchronous(FULL)", "foreign_keys(1)", "recursive_triggers(1)", "ignore_check_constraints(0)",
	"legacy_alter_table(0)",
}

func dsn(path string, params url.Values) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", path, err)
	}
	slashed := filepath.ToSlash(absolute)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	uri := url.URL{Scheme: "file", Path: slashed, RawQuery: params.Encode()}
	return uri.String(), nil
}

func openDB(path string, params url.Values) (*sql.DB, error) {
	name, err := dsn(path, params)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", name)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}
	return db, nil
}

func (s *Store) openWriter(ctx context.Context) error {
	db, err := openDB(s.path, url.Values{
		busyParam: {busyTimeout},
		"_pragma": append([]string{"journal_mode(WAL)"}, writerSettings...),
	})
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	s.writeDB = db
	if s.writer, err = db.Conn(ctx); err != nil {
		return fmt.Errorf("open the database: %w", err)
	}
	return checkConnection(ctx, s.writer)
}

func checkConnection(ctx context.Context, conn *sql.Conn) error {
	var version, journal string
	if err := conn.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version); err != nil {
		return fmt.Errorf("read the SQLite version: %w", err)
	}
	if olderVersion(version, sqliteRequired) {
		return fmt.Errorf("SQLite %s is older than %s", version, sqliteRequired)
	}
	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		return fmt.Errorf("read the journal mode: %w", err)
	}
	if journal != "wal" {
		return errors.New("the database cannot be put in WAL mode")
	}
	return nil
}

func olderVersion(version, required string) bool {
	have, want := strings.Split(version, "."), strings.Split(required, ".")
	for i := range want {
		h := 0
		if i < len(have) {
			h, _ = strconv.Atoi(have[i])
		}
		w, _ := strconv.Atoi(want[i])
		if h != w {
			return h < w
		}
	}
	return false
}

func openReaders(ctx context.Context, path string) (*sql.DB, error) {
	db, err := openDB(path, url.Values{
		"mode":    {"ro"},
		busyParam: {busyTimeout},
		"_pragma": {"query_only(1)"},
	})
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(max(minReaders, runtime.NumCPU()) + exportReaders)
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("open the read pool: %w", err), db.Close())
	}
	return db, nil
}

func (s *Store) release() error {
	var errs []error
	if s.readers != nil {
		errs = append(errs, s.readers.Close())
	}
	if s.writer != nil {
		errs = append(errs, s.writer.Close())
	}
	if s.writeDB != nil {
		errs = append(errs, s.writeDB.Close())
	}
	if s.lock != nil {
		errs = append(errs, s.lock.release())
	}
	return errors.Join(errs...)
}
