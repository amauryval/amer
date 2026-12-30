// Package demo loads the demonstration, a library, on an instance without any table.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// ErrNotEmpty refuses to load the demonstration beside tables already there.
var ErrNotEmpty = errors.New("the instance already has tables")

// Store is what the loading asks of the storage.
type Store interface {
	Describe(ctx context.Context) (store.Description, error)
	Change(ctx context.Context, change store.SchemaChange) (int, error)
	CreateVersion(ctx context.Context, change store.SchemaChange) (string, int, error)
	UsedVersion(api, name string)
	Apply(ctx context.Context, by rules.Who, writes []store.Write) ([]store.Record, error)
	CreateFile(ctx context.Context, by rules.Who, file store.NewFile) (store.Record, error)
	DeleteFile(ctx context.Context, by rules.Who, id string, base int64) error
	WriteDiagram(ctx context.Context, places map[string]store.Place) (map[string]store.Place, error)
}

// Contents keeps the contents of the covers, documents and data files.
type Contents interface {
	Keep(content io.Reader, name string) (store.FileData, error)
}

// Target is the instance the demonstration is loaded on.
type Target struct {
	Store    Store
	Contents Contents
}

// loading notes what it made, to remove it should it fail.
type loading struct {
	Target
	version int
	tables  []string
	files   []string
	// apis and versions are the named APIs and the frozen versions of the main one.
	apis, versions []string
}

func administrator() rules.Who {
	return rules.Who{Administrator: true}
}

// Load creates the tables of the demonstration with their records, dated from now, and returns their
// names. It returns ErrNotEmpty when a table exists, and on a failure leaves none of its own.
func Load(ctx context.Context, target Target, now time.Time) ([]string, error) {
	described, err := target.Store.Describe(ctx)
	if err != nil {
		return nil, fmt.Errorf("describe the tables: %w", err)
	}
	if len(described.Tables) > 0 {
		return nil, ErrNotEmpty
	}
	l := &loading{Target: target, version: described.Version}
	if err := l.run(ctx, now); err != nil {
		return nil, errors.Join(err, l.undo(context.WithoutCancel(ctx)))
	}
	return l.tables, nil
}

func (l *loading) run(ctx context.Context, now time.Time) error {
	tables := definitions()
	if err := l.createTables(ctx, tables); err != nil {
		return err
	}
	covers, err := l.keepCovers(ctx)
	if err != nil {
		return err
	}
	documents, err := l.keepDocuments(ctx)
	if err != nil {
		return err
	}
	dataFiles, err := l.keepDatasets(ctx, now)
	if err != nil {
		return err
	}
	if _, err := l.Store.Apply(ctx, administrator(), records(now, covers, documents, dataFiles)); err != nil {
		return fmt.Errorf("write the records: %w", err)
	}
	if _, err := l.Store.WriteDiagram(ctx, places(tables)); err != nil {
		return fmt.Errorf("arrange the diagram: %w", err)
	}
	return l.publishAPIs(ctx)
}

// createTables creates them one by one: a change made by another in between is a conflict.
func (l *loading) createTables(ctx context.Context, tables []table) error {
	for _, t := range tables {
		version, err := l.Store.Change(ctx, store.SchemaChange{
			Change: schema.Change{Table: t.name, Put: &t.definition}, Version: l.version,
		})
		if err != nil {
			return fmt.Errorf("create the table %q: %w", t.name, err)
		}
		l.version = version
		l.tables = append(l.tables, t.name)
	}
	return nil
}

// undo lets go of the APIs, then drops the tables created, those referencing before those
// referenced, then their files.
func (l *loading) undo(ctx context.Context) error {
	var failures []error
	for _, change := range l.published() {
		if err := l.change(ctx, change); err != nil {
			failures = append(failures, fmt.Errorf("delete a version of an API: %w", err))
		}
	}
	for _, name := range slices.Backward(l.tables) {
		if err := l.change(ctx, schema.Change{Table: name, Drop: true}); err != nil {
			failures = append(failures, fmt.Errorf("drop the table %q: %w", name, err))
		}
	}
	for _, id := range l.files {
		if err := l.Store.DeleteFile(ctx, administrator(), id, 0); err != nil {
			failures = append(failures, fmt.Errorf("delete a file: %w", err))
		}
	}
	return errors.Join(failures...)
}

// published are the changes deleting what was published: a table served cannot be dropped.
func (l *loading) published() []schema.Change {
	var changes []schema.Change
	for _, api := range l.apis {
		changes = append(changes, schema.Change{API: &schema.VersionChange{API: api, Drop: true}})
	}
	for _, name := range l.versions {
		changes = append(changes, schema.Change{API: &schema.VersionChange{Name: name, Drop: true}})
	}
	return changes
}

// change makes a change from the schema in place.
func (l *loading) change(ctx context.Context, change schema.Change) error {
	described, err := l.Store.Describe(ctx)
	if err != nil {
		return err
	}
	_, err = l.Store.Change(ctx, store.SchemaChange{Change: change, Version: described.Version})
	return err
}
