package store

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"
	"uuid"
)

const (
	metaEpoch       = "epoch"
	metaVersion     = "schema_version"
	metaFingerprint = "schema_fingerprint"
	// The rules of the tables: what the components say, and what the administrator set.
	metaComponentRules = "component_rules"
	metaProjectRules   = "project_rules"
	// The number of the last version of the main API frozen, which no other takes again; that of a
	// named one is under this key followed by ":" and its name.
	metaLastVersion = "api_last_version"
	// The table a copy is filling, "" when none is.
	metaCopy = "copied_table"
)

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// applied is one component file recorded as applied.
type applied struct {
	component   string
	number      int
	title       string
	fingerprint string
}

func (a applied) key() migrationKey {
	return migrationKey{a.component, a.number}
}

func initMeta(ctx context.Context, conn *sql.Conn) error {
	for _, statement := range []string{
		"CREATE TABLE IF NOT EXISTS _meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)",
		`CREATE TABLE IF NOT EXISTS _migrations (component TEXT NOT NULL, number INTEGER NOT NULL,
			title TEXT NOT NULL, fingerprint TEXT NOT NULL, applied_at TEXT NOT NULL,
			PRIMARY KEY (component, number))`,
		"CREATE TABLE IF NOT EXISTS _settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS _diagram (name TEXT PRIMARY KEY, x INTEGER NOT NULL, y INTEGER NOT NULL)",
		`CREATE TABLE IF NOT EXISTS _files (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version INTEGER NOT NULL,
			name TEXT NOT NULL, type TEXT NOT NULL, url TEXT, size INTEGER, digest TEXT,
			private INTEGER NOT NULL, width INTEGER, height INTEGER, content TEXT UNIQUE,
			sender TEXT, unheld_since TEXT, columns TEXT, CHECK ((content IS NULL) <> (url IS NULL)))`,
		`CREATE TABLE IF NOT EXISTS _jobs (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE,
			job TEXT NOT NULL, started_at TEXT NOT NULL, finished_at TEXT, started_by TEXT NOT NULL,
			state TEXT NOT NULL, step TEXT NOT NULL DEFAULT '', done INTEGER NOT NULL DEFAULT 0,
			total INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT '', summary TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE IF NOT EXISTS _changes_applied (name TEXT PRIMARY KEY, digest TEXT NOT NULL,
			script TEXT NOT NULL, applied_at TEXT NOT NULL, origin TEXT NOT NULL, opened TEXT NOT NULL)`,
	} {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create the system tables: %w", err)
		}
	}
	if err := addFileColumns(ctx, conn); err != nil {
		return err
	}
	if err := addJobSummary(ctx, conn); err != nil {
		return err
	}
	if err := initAPITables(ctx, conn); err != nil {
		return err
	}
	defaults := map[string]string{
		metaEpoch:          uuid.NewV7().String(),
		metaVersion:        "0",
		metaFingerprint:    fingerprintOf(nil),
		metaComponentRules: "{}",
		metaProjectRules:   "{}",
		metaLastVersion:    "0",
		metaCopy:           "",
	}
	for key, value := range defaults {
		_, err := conn.ExecContext(ctx, "INSERT OR IGNORE INTO _meta (key, value) VALUES (?, ?)", key, value)
		if err != nil {
			return fmt.Errorf("write %s: %w", key, err)
		}
	}
	return nil
}

// addFileColumns gives the files of a database made before the column of the types corrected.
func addFileColumns(ctx context.Context, conn *sql.Conn) error {
	known, err := countOne(ctx, conn, "SELECT count(*) FROM pragma_table_info('_files') WHERE name = 'columns'")
	if err != nil || known > 0 {
		return err
	}
	if _, err := conn.ExecContext(ctx, "ALTER TABLE _files ADD COLUMN columns TEXT"); err != nil {
		return fmt.Errorf("add the types of the columns to the files: %w", err)
	}
	return nil
}

func addJobSummary(ctx context.Context, conn *sql.Conn) error {
	known, err := countOne(ctx, conn, "SELECT count(*) FROM pragma_table_info('_jobs') WHERE name = 'summary'")
	if err != nil || known > 0 {
		return err
	}
	if _, err := conn.ExecContext(ctx, "ALTER TABLE _jobs ADD COLUMN summary TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("add job summaries: %w", err)
	}
	return nil
}

func readMeta(ctx context.Context, db querier, key string) (string, error) {
	var value string
	if err := db.QueryRowContext(ctx, "SELECT value FROM _meta WHERE key = ?", key).Scan(&value); err != nil {
		return "", fmt.Errorf("read %s: %w", key, err)
	}
	return value, nil
}

func writeMeta(ctx context.Context, conn *sql.Conn, key, value string) error {
	if _, err := conn.ExecContext(ctx, "UPDATE _meta SET value = ? WHERE key = ?", value, key); err != nil {
		return fmt.Errorf("write %s: %w", key, err)
	}
	return nil
}

func readSchemaVersion(ctx context.Context, db querier) (int, error) {
	return readNumber(ctx, db, metaVersion)
}

func readNumber(ctx context.Context, db querier, key string) (int, error) {
	value, err := readMeta(ctx, db, key)
	if err != nil {
		return 0, err
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", key, err)
	}
	return number, nil
}

// readApplied returns the files applied.
func readApplied(ctx context.Context, db querier) ([]applied, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT component, number, title, fingerprint FROM _migrations ORDER BY component, number")
	if err != nil {
		return nil, fmt.Errorf("read the applied migrations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var all []applied
	for rows.Next() {
		var a applied
		if err := rows.Scan(&a.component, &a.number, &a.title, &a.fingerprint); err != nil {
			return nil, fmt.Errorf("read an applied migration: %w", err)
		}
		all = append(all, a)
	}
	return all, rows.Err()
}

func recordMigration(ctx context.Context, conn *sql.Conn, m migration) error {
	_, err := conn.ExecContext(ctx,
		"INSERT INTO _migrations (component, number, title, fingerprint, applied_at) VALUES (?, ?, ?, ?, ?)",
		m.component, m.number, m.title, m.fingerprint, formatInstant(time.Now()))
	if err != nil {
		return fmt.Errorf("record %s: %w", m, err)
	}
	return nil
}
