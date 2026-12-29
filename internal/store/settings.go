package store

import (
	"context"
	"database/sql"
	"fmt"
)

// ReadSettings lists the settings kept, by name.
func (s *Store) ReadSettings(ctx context.Context) (map[string]string, error) {
	var kept map[string]string
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, _ *catalog) error {
		rows, err := tx.QueryContext(ctx, "SELECT key, value FROM _settings")
		if err != nil {
			return fmt.Errorf("read the settings: %w", err)
		}
		defer func() { _ = rows.Close() }()
		kept = map[string]string{}
		for rows.Next() {
			var key, value string
			if err := rows.Scan(&key, &value); err != nil {
				return fmt.Errorf("read a setting: %w", err)
			}
			kept[key] = value
		}
		return rows.Err()
	})
	return kept, err
}

// WriteSettings keeps the settings changed and forgets those removed, all or none.
func (s *Store) WriteSettings(ctx context.Context, changed map[string]string, removed []string) error {
	return s.Write(ctx, func(tx *Tx) error {
		for key, value := range changed {
			_, err := tx.exec(`INSERT INTO _settings (key, value) VALUES (?, ?)
				ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value)
			if err != nil {
				return err
			}
		}
		for _, key := range removed {
			if _, err := tx.exec("DELETE FROM _settings WHERE key = ?", key); err != nil {
				return err
			}
		}
		return nil
	})
}
