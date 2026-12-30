package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/amauryval/amer/internal/schema"
)

// Place is where the card of a table is in the diagram of the administration.
type Place struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// ReadDiagram lists the places kept, by table, those of the tables that exist.
func (s *Store) ReadDiagram(ctx context.Context) (map[string]Place, error) {
	var kept map[string]Place
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		rows, err := tx.QueryContext(ctx, "SELECT name, x, y FROM _diagram")
		if err != nil {
			return fmt.Errorf("read the diagram: %w", err)
		}
		defer func() { _ = rows.Close() }()
		kept = map[string]Place{}
		for rows.Next() {
			var name string
			var place Place
			if err := rows.Scan(&name, &place.X, &place.Y); err != nil {
				return fmt.Errorf("read a place of the diagram: %w", err)
			}
			if _, exists := current.tables[name]; exists {
				kept[name] = place
			}
		}
		return rows.Err()
	})
	return kept, err
}

// WriteDiagram replaces every place, leaving out the tables that do not exist, and returns what is kept.
func (s *Store) WriteDiagram(ctx context.Context, places map[string]Place) (map[string]Place, error) {
	var kept map[string]Place
	err := s.Write(ctx, func(tx *Tx) error {
		if _, err := tx.exec("DELETE FROM _diagram"); err != nil {
			return err
		}
		kept = map[string]Place{}
		for name, place := range places {
			if _, exists := tx.catalog.tables[name]; !exists {
				continue
			}
			_, err := tx.exec("INSERT INTO _diagram (name, x, y) VALUES (?, ?, ?)", name, place.X, place.Y)
			if err != nil {
				return err
			}
			kept[name] = place
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return kept, nil
}

// forgetPlaces leaves no place to a table made later under the name of one gone.
func forgetPlaces(ctx context.Context, conn *sql.Conn, gone []string) error {
	for _, name := range gone {
		if _, err := conn.ExecContext(ctx, "DELETE FROM _diagram WHERE name = ?", name); err != nil {
			return fmt.Errorf("forget the place of %q: %w", name, err)
		}
	}
	return nil
}

// renamePlace moves the place of a table to its new name, over one left there by a table dropped.
func renamePlace(ctx context.Context, conn *sql.Conn, rename schema.TableRename) error {
	if err := forgetPlaces(ctx, conn, []string{rename.To}); err != nil {
		return err
	}
	_, err := conn.ExecContext(ctx, "UPDATE _diagram SET name = ? WHERE name = ?", rename.To, rename.From)
	if err != nil {
		return fmt.Errorf("move the place of %q: %w", rename.From, err)
	}
	return nil
}
