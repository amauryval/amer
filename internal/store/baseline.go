package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// applyBaseline records the structure in place as the first migration, written now or given.
func (s *Store) applyBaseline(ctx context.Context, plan projectPlan, wrote *string) error {
	switch {
	case plan.written:
		return s.writeStart(ctx, wrote)
	case plan.start != nil:
		if err := s.checkStart(ctx, *plan.start); err != nil {
			return err
		}
		return recordChange(ctx, s.writer, newChange(plan.start.name, plan.start.script, MigrationFromFile, nil))
	default:
		return nil
	}
}

// writeStart writes the file making the structure in place, and records it as applied.
func (s *Store) writeStart(ctx context.Context, wrote *string) error {
	script, err := s.startScript(ctx)
	if err != nil {
		return fmt.Errorf("write the structure in place: %w", err)
	}
	name := time.Now().UTC().Format(nameTime) + startSuffix
	if err := recordChange(ctx, s.writer, newChange(name, script, MigrationFromAdmin, nil)); err != nil {
		return err
	}
	*wrote = name
	return s.migrations.Writer.Write(name, []byte(script))
}

// startScript makes again, as the database holds it, what is not a component's nor the engine's.
func (s *Store) startScript(ctx context.Context) (string, error) {
	statements, err := s.ownStatements(ctx)
	if err != nil {
		return "", err
	}
	kept, err := readLayers(ctx, s.writer)
	if err != nil {
		return "", err
	}
	rules, err := s.startRules(ctx, kept.project)
	if err != nil {
		return "", err
	}
	return encodeStep(statements, rules, projectStep{})
}

// startRules writes the rules of the project with every number of version ever taken, those deleted
// as such, so that the next one stays right.
func (s *Store) startRules(ctx context.Context, project *schema.Rules) (string, error) {
	rules, err := project.Encode()
	if err != nil {
		return "", err
	}
	versions, err := everyVersion(ctx, s.writer)
	if err != nil || len(versions) == 0 {
		return rules, err
	}
	block, err := schema.DecodeBlock([]byte(rules))
	if err != nil {
		return "", err
	}
	block.SetVersions(versions)
	return block.Encode()
}

func (s *Store) ownStatements(ctx context.Context) (statements []string, err error) {
	rows, err := s.writer.QueryContext(ctx, `SELECT tbl_name, sql FROM sqlite_schema
		WHERE sql IS NOT NULL AND substr(name, 1, 1) <> '_' AND substr(tbl_name, 1, 1) <> '_'
		AND lower(substr(name, 1, 7)) <> 'sqlite_'
		ORDER BY CASE type WHEN 'table' THEN 0 WHEN 'index' THEN 1 WHEN 'view' THEN 2 ELSE 3 END, name`)
	if err != nil {
		return nil, fmt.Errorf("read the schema: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var table, statement string
		if err := rows.Scan(&table, &statement); err != nil {
			return nil, fmt.Errorf("read the schema: %w", err)
		}
		if s.componentOf(table) == "" {
			statements = append(statements, strings.TrimSpace(statement))
		}
	}
	return statements, rows.Err()
}

// checkStart makes the file on an empty database and holds the result against the structure in place.
func (s *Store) checkStart(ctx context.Context, file projectFile) (err error) {
	dir, err := os.MkdirTemp(filepath.Dir(s.path), "baseline-*")
	if err != nil {
		return fmt.Errorf("create a database to compare with: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	made, err := s.structureMadeBy(ctx, dir, file)
	if err != nil {
		return &MigrationError{File: file.name, Reason: err}
	}
	present, err := readStructure(ctx, s.writer)
	if err != nil {
		return err
	}
	if differs := present.firstDifference(made); differs != "" {
		return refused(file.name, "it does not make the structure in place: %s differs", differs)
	}
	return nil
}

func (s *Store) structureMadeBy(ctx context.Context, dir string, file projectFile) (made structure, err error) {
	scratch := newStore(Options{Dir: dir, Series: s.series, Logger: s.logger})
	defer func() { err = errors.Join(err, scratch.release()) }()
	if err := scratch.openWriter(ctx); err != nil {
		return made, err
	}
	if err := initMeta(ctx, scratch.writer); err != nil {
		return made, err
	}
	components, err := pendingMigrations(s.series, nil)
	if err != nil {
		return made, err
	}
	err = scratch.transaction(ctx, 1, func(ctx context.Context) error {
		if err := scratch.applyFiles(ctx, components); err != nil {
			return err
		}
		if _, err := scratch.applyFile(ctx, file); err != nil {
			return err
		}
		made, err = readStructure(ctx, scratch.writer)
		return err
	})
	return made, err
}
