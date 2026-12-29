package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// VersionRecord is a version of the API with its last use, nil when it answered no request.
type VersionRecord struct {
	schema.Version
	LastUsedAt *time.Time `json:"last_used_at"`
}

// VersionList is the version of the schema, the current version of the API with its last use, and
// the frozen ones by number.
type VersionList struct {
	Version       int             `json:"version"`
	Current       string          `json:"current"`
	CurrentUsedAt *time.Time      `json:"current_used_at"`
	Versions      []VersionRecord `json:"versions"`
}

// CreateVersion freezes the current version of the API, the change being one of a version of no
// name, and returns its name with the new version of the schema.
func (s *Store) CreateVersion(ctx context.Context, change SchemaChange) (string, int, error) {
	version, effect, err := s.change(ctx, change)
	if err != nil {
		return "", 0, err
	}
	return effect.Created, version, nil
}

// RetireVersions applies a retirement, and returns the names of the versions before the one it keeps
// with the version of the schema.
func (s *Store) RetireVersions(ctx context.Context, change SchemaChange) ([]string, int, error) {
	version, effect, err := s.change(ctx, change)
	if err != nil {
		return nil, 0, err
	}
	return effect.Retired, version, nil
}

// ListVersions lists the versions of the API.
func (s *Store) ListVersions(ctx context.Context) (VersionList, error) {
	var list VersionList
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		kept, err := readUses(ctx, tx)
		if err != nil {
			return err
		}
		lastUse := func(name string) *time.Time {
			number, _ := schema.VersionNumber(name)
			return s.uses.latest(number, kept[number])
		}
		name := current.schema.CurrentName()
		list = VersionList{Version: current.version, Current: name, CurrentUsedAt: lastUse(name),
			Versions: []VersionRecord{}}
		for _, version := range current.schema.Versions {
			list.Versions = append(list.Versions, VersionRecord{Version: version, LastUsedAt: lastUse(version.Name)})
		}
		return nil
	})
	return list, err
}

// readVersions returns the versions, by number; a database never opened since has no table of them.
func readVersions(ctx context.Context, db querier) (versions []schema.Version, err error) {
	found, err := countOne(ctx, db, "SELECT count(*) FROM sqlite_schema WHERE name = '_api_versions'")
	if err != nil || found == 0 {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT number, content FROM _api_versions ORDER BY number")
	if err != nil {
		return nil, fmt.Errorf("read the versions of the API: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var number int
		var content string
		if err := rows.Scan(&number, &content); err != nil {
			return nil, fmt.Errorf("read a version of the API: %w", err)
		}
		version := schema.Version{Name: schema.VersionName(number)}
		if err := json.Unmarshal([]byte(content), &version.VersionContent); err != nil {
			return nil, fmt.Errorf("read the version %s: %w", version.Name, err)
		}
		versions = append(versions, version)
	}
	return versions, rows.Err()
}

// readLastVersion is the number of the last version frozen; a database never opened since holds none.
func readLastVersion(ctx context.Context, db querier) (int, error) {
	last, err := readNumber(ctx, db, metaLastVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return last, err
}

// everyVersion is, by name, what each number ever taken holds, nil for a version deleted.
func everyVersion(ctx context.Context, db querier) (map[string]*schema.VersionContent, error) {
	last, err := readNumber(ctx, db, metaLastVersion)
	if err != nil {
		return nil, err
	}
	versions, err := readVersions(ctx, db)
	if err != nil {
		return nil, err
	}
	every := map[string]*schema.VersionContent{}
	for number := 1; number <= last; number++ {
		every[schema.VersionName(number)] = nil
	}
	for _, version := range versions {
		every[version.Name] = &version.VersionContent
	}
	return every, nil
}

// writeVersions puts in place the versions given by name, nil deleting one, and keeps the last
// number taken.
func writeVersions(ctx context.Context, conn *sql.Conn, changed map[string]*schema.VersionContent) error {
	for _, name := range slices.Sorted(maps.Keys(changed)) {
		number, _ := schema.VersionNumber(name)
		if err := writeVersion(ctx, conn, number, changed[name]); err != nil {
			return fmt.Errorf("write the version %s: %w", name, err)
		}
		last, err := readNumber(ctx, conn, metaLastVersion)
		if err != nil {
			return err
		}
		if err := writeMeta(ctx, conn, metaLastVersion, strconv.Itoa(max(last, number))); err != nil {
			return err
		}
	}
	return nil
}

func writeVersion(ctx context.Context, conn *sql.Conn, number int, content *schema.VersionContent) error {
	if content == nil {
		if _, err := conn.ExecContext(ctx, "DELETE FROM _api_versions WHERE number = ?", number); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, "DELETE FROM _api_uses WHERE number = ?", number)
		return err
	}
	data, err := json.Marshal(content)
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, `INSERT INTO _api_versions (number, content) VALUES (?, ?)
		ON CONFLICT (number) DO UPDATE SET content = excluded.content`, number, string(data))
	return err
}
