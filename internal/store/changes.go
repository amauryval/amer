package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

// The origins of a record of a migration.
const (
	MigrationFromFile  = "file"
	MigrationFromAdmin = "admin"
)

// MigrationRecord is one migration of the project applied.
type MigrationRecord struct {
	Name      string    `json:"name"`
	AppliedAt time.Time `json:"applied_at"`
	Origin    string    `json:"origin"`
	// Opened names what it opened to the public: tables, and fields as table.field.
	Opened []string `json:"opened"`
	// Missing reports one absent from the files given.
	Missing bool `json:"missing"`
}

// MigrationList is the migrations applied, latest first.
type MigrationList struct {
	Given   bool              `json:"given"`
	Written bool              `json:"written"`
	Applied []MigrationRecord `json:"applied"`
}

// appliedChange is a record with its text, as _changes_applied keeps it.
type appliedChange struct {
	name, digest, script, origin string
	appliedAt                    string
	opened                       []string
}

func newChange(name, script, origin string, opened []string) appliedChange {
	return appliedChange{name: name, digest: fingerprintOf([]string{script}), script: script, origin: origin,
		appliedAt: formatInstant(time.Now()), opened: opened}
}

// ListMigrations lists the migrations applied, each with whether it is missing from those given.
func (s *Store) ListMigrations(ctx context.Context) (MigrationList, error) {
	list := MigrationList{Given: s.migrations.given(), Written: s.migrations.Writer != nil,
		Applied: []MigrationRecord{}}
	var names []string
	if list.Given {
		var err error
		if names, err = s.migrations.names(); err != nil {
			return list, err
		}
	}
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, _ *catalog) error {
		done, err := readChanges(ctx, tx)
		if err != nil {
			return err
		}
		list.Applied = list.Applied[:0]
		for _, c := range slices.Backward(done) {
			at, err := time.Parse(time.RFC3339Nano, c.appliedAt)
			if err != nil {
				return fmt.Errorf("read the instant of %s: %w", c.name, err)
			}
			list.Applied = append(list.Applied, MigrationRecord{Name: c.name, AppliedAt: at, Origin: c.origin,
				Opened: c.opened, Missing: list.Given && !slices.Contains(names, c.name)})
		}
		return nil
	})
	return list, err
}

// MigrationText returns the text of a migration applied, ErrNotFound when there is none of that name.
func (s *Store) MigrationText(ctx context.Context, name string) (string, error) {
	var script string
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, _ *catalog) error {
		err := tx.QueryRowContext(ctx, "SELECT script FROM _changes_applied WHERE name = ?", name).Scan(&script)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	})
	return script, err
}

// readChanges returns the records, in the order of their names.
func readChanges(ctx context.Context, db querier) ([]appliedChange, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT name, digest, script, applied_at, origin, opened FROM _changes_applied ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("read the changes applied: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var all []appliedChange
	for rows.Next() {
		var c appliedChange
		var opened string
		if err := rows.Scan(&c.name, &c.digest, &c.script, &c.appliedAt, &c.origin, &opened); err != nil {
			return nil, fmt.Errorf("read a change applied: %w", err)
		}
		if err := json.Unmarshal([]byte(opened), &c.opened); err != nil {
			return nil, fmt.Errorf("read what %s opened: %w", c.name, err)
		}
		all = append(all, c)
	}
	return all, rows.Err()
}

func recordChange(ctx context.Context, conn *sql.Conn, c appliedChange) error {
	if c.opened == nil {
		c.opened = []string{}
	}
	opened, err := json.Marshal(c.opened)
	if err == nil {
		_, err = conn.ExecContext(ctx, `INSERT INTO _changes_applied (name, digest, script, applied_at, origin, opened)
			VALUES (?, ?, ?, ?, ?, ?)`, c.name, c.digest, c.script, c.appliedAt, c.origin, string(opened))
	}
	if err != nil {
		return fmt.Errorf("record %s: %w", c.name, err)
	}
	return nil
}

// removeUnrecorded removes the file of a migration whose record was not committed.
func (s *Store) removeUnrecorded(ctx context.Context, name string) error {
	var kept int
	err := s.writer.QueryRowContext(context.WithoutCancel(ctx),
		"SELECT count(*) FROM _changes_applied WHERE name = ?", name).Scan(&kept)
	if err != nil || kept > 0 {
		return err
	}
	return s.migrations.Writer.Remove(name)
}
