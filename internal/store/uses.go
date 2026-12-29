package store

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// usesEvery is how often the last uses of the versions are written.
const usesEvery = time.Minute

// usedKey is a version of an API, "" the main one, by its number.
type usedKey struct {
	api    string
	number int
}

// uses holds the last use of each version, to the minute.
type uses struct {
	mu        sync.Mutex
	at        map[usedKey]time.Time
	unwritten map[usedKey]bool
}

// UsedVersion records that the version of that name of an API answered a request now.
func (s *Store) UsedVersion(api, name string) {
	number, known := schema.VersionNumber(name)
	if !known {
		return
	}
	now := time.Now().UTC().Truncate(time.Minute)
	key := usedKey{api, number}
	s.uses.mu.Lock()
	defer s.uses.mu.Unlock()
	if s.uses.at[key].Equal(now) {
		return
	}
	if s.uses.at == nil {
		s.uses.at, s.uses.unwritten = map[usedKey]time.Time{}, map[usedKey]bool{}
	}
	s.uses.at[key], s.uses.unwritten[key] = now, true
}

// rename moves the uses held of an API to its new name.
func (u *uses) rename(rename schema.APIRename) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for key, at := range u.at {
		if key.api != rename.From {
			continue
		}
		moved := usedKey{rename.To, key.number}
		if at.After(u.at[moved]) {
			u.at[moved] = at
		}
		if u.unwritten[key] {
			u.unwritten[moved] = true
		}
		delete(u.at, key)
		delete(u.unwritten, key)
	}
}

// latest is the later of the use written and the one in memory, nil when there is neither.
func (u *uses) latest(key usedKey, written time.Time) *time.Time {
	u.mu.Lock()
	defer u.mu.Unlock()
	if at := u.at[key]; at.After(written) {
		written = at
	}
	if written.IsZero() {
		return nil
	}
	return &written
}

// take returns the uses not written yet.
func (u *uses) take() map[usedKey]time.Time {
	u.mu.Lock()
	defer u.mu.Unlock()
	taken := map[usedKey]time.Time{}
	for key := range u.unwritten {
		taken[key] = u.at[key]
	}
	clear(u.unwritten)
	return taken
}

func (u *uses) giveBack(taken map[usedKey]time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for key := range taken {
		u.unwritten[key] = true
	}
}

// writeUses writes, on the writer's goroutine, the uses recorded since the last time. The version of
// the schema does not move.
func (s *Store) writeUses() {
	taken := s.uses.take()
	if len(taken) == 0 {
		return
	}
	if err := s.commitUses(context.Background(), taken); err != nil {
		rollback(s.writer)
		s.uses.giveBack(taken)
		s.logger.Error("write the last uses of the versions", "error", err)
	}
}

func (s *Store) commitUses(ctx context.Context, taken map[usedKey]time.Time) error {
	if _, err := s.writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	current := s.catalog.Load().schema
	for key, at := range taken {
		if _, standing := current.Named(key.api, schema.VersionName(key.number)); standing == schema.NoVersion {
			continue
		}
		_, err := s.writer.ExecContext(ctx, `INSERT INTO _api_uses (api, number, used_at) VALUES (?, ?, ?)
			ON CONFLICT (api, number) DO UPDATE SET used_at = excluded.used_at`,
			cmp.Or(key.api, schema.MainAPI), key.number, formatInstant(at))
		if err != nil {
			return err
		}
	}
	return s.guard.commit(ctx, s.writer)
}

func readUses(ctx context.Context, db querier) (kept map[usedKey]time.Time, err error) {
	rows, err := db.QueryContext(ctx, "SELECT api, number, used_at FROM _api_uses")
	if err != nil {
		return nil, fmt.Errorf("read the last uses: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	kept = map[usedKey]time.Time{}
	for rows.Next() {
		var key usedKey
		var written string
		if err := rows.Scan(&key.api, &key.number, &written); err != nil {
			return nil, fmt.Errorf("read a last use: %w", err)
		}
		if key.api == schema.MainAPI {
			key.api = ""
		}
		if kept[key], err = time.Parse(time.RFC3339Nano, written); err != nil {
			return nil, fmt.Errorf("read a last use: %w", err)
		}
	}
	return kept, rows.Err()
}
