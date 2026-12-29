package store

import (
	"context"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// projectPlan is what a start does of the project's migrations.
type projectPlan struct {
	pending []projectFile
	// written asks for the structure in place to become the first file.
	written bool
	// start is a first file to take as applied if it makes the structure in place, nil otherwise.
	start *projectFile
}

func (p projectPlan) empty() bool {
	return len(p.pending) == 0 && !p.written && p.start == nil
}

// planProject refuses what cannot be applied, before anything is touched.
func (s *Store) planProject(ctx context.Context) (projectPlan, error) {
	if !s.migrations.given() {
		return projectPlan{}, nil
	}
	files, err := s.migrations.read()
	if err != nil {
		return projectPlan{}, err
	}
	done, err := readChanges(ctx, s.writer)
	if err != nil {
		return projectPlan{}, err
	}
	if len(done) == 0 {
		return s.planFirst(ctx, files)
	}
	return s.planNext(files, done)
}

// planFirst handles migrations given for the first time.
func (s *Store) planFirst(ctx context.Context, files []projectFile) (projectPlan, error) {
	holds, err := s.holdsStructure(ctx)
	switch {
	case err != nil || !holds:
		return projectPlan{pending: files}, err
	case len(files) == 0 && s.checking:
		// The start that follows the check writes the first file.
		return projectPlan{}, nil
	case len(files) == 0 && s.migrations.Writer != nil:
		return projectPlan{written: true}, nil
	case len(files) > 0 && strings.HasSuffix(files[0].name, startSuffix):
		return projectPlan{start: &files[0], pending: files[1:]}, nil
	default:
		var first string
		if len(files) > 0 {
			first = files[0].name
		}
		return projectPlan{}, refused(first, "the database holds tables and no migration was applied to it: "+
			"the first file must be a _start.sql making them, or the migrations written and none given")
	}
}

func (s *Store) planNext(files []projectFile, done []appliedChange) (projectPlan, error) {
	recorded := map[string]appliedChange{}
	for _, c := range done {
		recorded[c.name] = c
	}
	var plan projectPlan
	for _, file := range files {
		c, known := recorded[file.name]
		delete(recorded, file.name)
		switch {
		case !known:
			plan.pending = append(plan.pending, file)
		case c.digest != file.digest:
			return plan, refused(file.name, "modified since it was applied")
		}
	}
	missing := slices.DeleteFunc(slices.Clone(done), func(c appliedChange) bool {
		_, absent := recorded[c.name]
		return !absent
	})
	for _, c := range missing {
		if len(plan.pending) > 0 {
			return plan, refused(c.name, "applied here and missing from those given: bring it back before %s",
				plan.pending[0].name)
		}
		s.logger.Warn("A migration applied here is missing from those given", "migration", c.name)
	}
	return plan, nil
}

// holdsStructure reports tables of the project, or rules it set.
func (s *Store) holdsStructure(ctx context.Context) (bool, error) {
	tables, err := listTables(ctx, s.writer, "table", "virtual")
	if err != nil {
		return false, err
	}
	if slices.ContainsFunc(tables, func(name string) bool { return s.componentOf(name) == "" }) {
		return true, nil
	}
	kept, err := readLayers(ctx, s.writer)
	if err != nil {
		return false, err
	}
	last, numbers, err := readNumbers(ctx, s.writer)
	return !kept.project.Empty() || last > 0 || len(numbers) > 0, err
}

// componentOf names the component a table belongs to, "" for the project's.
func (s *Store) componentOf(table string) string {
	return schema.Instance{Components: s.components()}.Component(table)
}

// startRecording records the changes where migrations are given, and on from then.
func (s *Store) startRecording(ctx context.Context) error {
	s.recording = s.migrations.given()
	if s.recording {
		return nil
	}
	done, err := readChanges(ctx, s.writer)
	if err != nil {
		return err
	}
	if s.recording = len(done) > 0; s.recording {
		s.logger.Warn("Migrations were applied to this database and none are given: the changes of the tables " +
			"are recorded, to be brought back")
	}
	return nil
}
