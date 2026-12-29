package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// VersionRecord is a version of an API with its last use, nil when it answered no request.
type VersionRecord struct {
	schema.Version
	LastUsedAt *time.Time `json:"last_used_at"`
}

// APIRecord is one API: its current version with its last use and what it serves, that of the main
// one following the tables, and the frozen ones by number.
type APIRecord struct {
	Name          string                `json:"name"`
	Current       string                `json:"current"`
	CurrentUsedAt *time.Time            `json:"current_used_at"`
	Tables        []schema.VersionTable `json:"tables"`
	Versions      []VersionRecord       `json:"versions"`
}

// APIList is the version of the schema and the APIs, main first then by name.
type APIList struct {
	Version int         `json:"version"`
	APIs    []APIRecord `json:"apis"`
}

// CreateVersion applies a freeze or the creation of an API, and returns the name of the version
// frozen, or of the first one made, with the new version of the schema.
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

// ListAPIs lists the APIs and their versions.
func (s *Store) ListAPIs(ctx context.Context) (APIList, error) {
	var list APIList
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		kept, err := readUses(ctx, tx)
		if err != nil {
			return err
		}
		list = APIList{Version: current.version}
		for _, api := range append([]string{""}, current.schema.APINames()...) {
			list.APIs = append(list.APIs, s.apiRecord(current.schema, api, kept))
		}
		return nil
	})
	return list, err
}

func (s *Store) apiRecord(current *schema.Schema, api string, kept map[usedKey]time.Time) APIRecord {
	lastUse := func(name string) *time.Time {
		number, _ := schema.VersionNumber(name)
		key := usedKey{api, number}
		return s.uses.latest(key, kept[key])
	}
	history, _ := current.History(api)
	name := history.CurrentName()
	record := APIRecord{Name: cmp.Or(api, schema.MainAPI), Current: name, CurrentUsedAt: lastUse(name),
		Versions: []VersionRecord{}}
	if history.Current != nil {
		record.Tables = history.Current.Tables
	} else {
		record.Tables = schema.MainTables(current.Tables)
	}
	for _, version := range history.Frozen {
		record.Versions = append(record.Versions, VersionRecord{Version: version, LastUsedAt: lastUse(version.Name)})
	}
	return record
}

// readVersions returns those kept, by number: of the main API and of each named one. A database never
// opened since has no table of them, or one of the main API alone.
func readVersions(ctx context.Context, db querier) (main []schema.Version, named map[string][]schema.Version,
	err error,
) {
	found, err := countOne(ctx, db, "SELECT count(*) FROM sqlite_schema WHERE name = '_api_versions'")
	if err != nil || found == 0 {
		return nil, nil, err
	}
	former, err := keyedByNumber(ctx, db, "_api_versions")
	if err != nil {
		return nil, nil, err
	}
	query := "SELECT api, number, content FROM _api_versions ORDER BY api, number"
	if former {
		query = "SELECT 'main', number, content FROM _api_versions ORDER BY number"
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("read the versions of the APIs: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var api, content string
		var number int
		if err := rows.Scan(&api, &number, &content); err != nil {
			return nil, nil, fmt.Errorf("read a version of an API: %w", err)
		}
		version := schema.Version{Name: schema.VersionName(number)}
		if err := json.Unmarshal([]byte(content), &version.VersionContent); err != nil {
			return nil, nil, fmt.Errorf("read the version %s of %s: %w", version.Name, api, err)
		}
		schema.AllowAll(version.Tables)
		if api == schema.MainAPI {
			main = append(main, version)
			continue
		}
		if named == nil {
			named = map[string][]schema.Version{}
		}
		named[api] = append(named[api], version)
	}
	return main, named, rows.Err()
}

// everyVersion is, by qualified name, what each number ever taken holds, nil for a version deleted.
func everyVersion(ctx context.Context, db querier) (map[string]*schema.VersionContent, error) {
	last, numbers, err := readNumbers(ctx, db)
	if err != nil {
		return nil, err
	}
	main, named, err := readVersions(ctx, db)
	if err != nil {
		return nil, err
	}
	if numbers == nil {
		numbers = map[string]int{}
	}
	numbers[""] = last
	every := map[string]*schema.VersionContent{}
	for api, taken := range numbers {
		for number := 1; number <= taken; number++ {
			every[schema.QualifiedName(api, schema.VersionName(number))] = nil
		}
	}
	for _, version := range (&schema.Schema{Versions: main, APIs: named}).Kept() {
		every[version.Name] = &version.VersionContent
	}
	return every, nil
}

// writeVersions puts in place the versions given by qualified name, nil deleting one, and keeps the
// last numbers taken.
func writeVersions(ctx context.Context, conn *sql.Conn, changed map[string]*schema.VersionContent) error {
	for _, name := range slices.Sorted(maps.Keys(changed)) {
		api, version := schema.SplitName(name)
		number, _ := schema.VersionNumber(version)
		if err := writeVersion(ctx, conn, usedKey{api, number}, changed[name]); err != nil {
			return fmt.Errorf("write the version %s: %w", name, err)
		}
		if err := keepNumber(ctx, conn, api, number); err != nil {
			return err
		}
	}
	return nil
}

func writeVersion(ctx context.Context, conn *sql.Conn, key usedKey, content *schema.VersionContent) error {
	api := cmp.Or(key.api, schema.MainAPI)
	if content == nil {
		for _, table := range apiTables {
			_, err := conn.ExecContext(ctx, "DELETE FROM "+table.name+" WHERE api = ? AND number = ?",
				api, key.number)
			if err != nil {
				return err
			}
		}
		return nil
	}
	data, err := json.Marshal(content)
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, `INSERT INTO _api_versions (api, number, content) VALUES (?, ?, ?)
		ON CONFLICT (api, number) DO UPDATE SET content = excluded.content`, api, key.number, string(data))
	return err
}
