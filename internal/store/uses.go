package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// usesEvery is how often the last uses of the versions are written.
const usesEvery = time.Minute

// uses holds the last use of each version of the API, by number, to the minute.
type uses struct {
	mu        sync.Mutex
	at        map[int]time.Time
	unwritten map[int]bool
}

// UsedVersion records that the version of that name answered a request now.
func (s *Store) UsedVersion(name string) {
	number, known := schema.VersionNumber(name)
	if !known {
		return
	}
	now := time.Now().UTC().Truncate(time.Minute)
	s.uses.mu.Lock()
	defer s.uses.mu.Unlock()
	if s.uses.at[number].Equal(now) {
		return
	}
	if s.uses.at == nil {
		s.uses.at, s.uses.unwritten = map[int]time.Time{}, map[int]bool{}
	}
	s.uses.at[number], s.uses.unwritten[number] = now, true
}

// latest is the later of the use written and the one in memory, nil when there is neither.
func (u *uses) latest(number int, written time.Time) *time.Time {
	u.mu.Lock()
	defer u.mu.Unlock()
	if at := u.at[number]; at.After(written) {
		written = at
	}
	if written.IsZero() {
		return nil
	}
	return &written
}

// take returns the uses not written yet.
func (u *uses) take() map[int]time.Time {
	u.mu.Lock()
	defer u.mu.Unlock()
	taken := map[int]time.Time{}
	for number := range u.unwritten {
		taken[number] = u.at[number]
	}
	clear(u.unwritten)
	return taken
}

func (u *uses) giveBack(taken map[int]time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for number := range taken {
		u.unwritten[number] = true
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

func (s *Store) commitUses(ctx context.Context, taken map[int]time.Time) error {
	if _, err := s.writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	current := s.catalog.Load().schema
	for number, at := range taken {
		if _, standing := current.Named(schema.VersionName(number)); standing == schema.NoVersion {
			continue
		}
		_, err := s.writer.ExecContext(ctx, `INSERT INTO _api_uses (number, used_at) VALUES (?, ?)
			ON CONFLICT (number) DO UPDATE SET used_at = excluded.used_at`, number, formatInstant(at))
		if err != nil {
			return err
		}
	}
	return s.guard.commit(ctx, s.writer)
}

func readUses(ctx context.Context, db querier) (kept map[int]time.Time, err error) {
	rows, err := db.QueryContext(ctx, "SELECT number, used_at FROM _api_uses")
	if err != nil {
		return nil, fmt.Errorf("read the last uses: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	kept = map[int]time.Time{}
	for rows.Next() {
		var number int
		var written string
		if err := rows.Scan(&number, &written); err != nil {
			return nil, fmt.Errorf("read a last use: %w", err)
		}
		if kept[number], err = time.Parse(time.RFC3339Nano, written); err != nil {
			return nil, fmt.Errorf("read a last use: %w", err)
		}
	}
	return kept, rows.Err()
}
