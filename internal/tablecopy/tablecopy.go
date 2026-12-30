// Package tablecopy makes a table of the rows of a data file: it tells what the copy would do, then
// runs it as a job of Amer, all or nothing.
package tablecopy

import (
	"context"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	maxRows = 1_000_000
	// CodeRefusedRows is a copy asked of a file with rows it would refuse, without leaving them out.
	CodeRefusedRows = "refused_rows"
)

// RefusedError is a copy that would refuse rows and was not told to leave them out.
type RefusedError struct {
	Rows int64
}

func (e *RefusedError) Error() string {
	return CodeRefusedRows
}

// Field is one field of the table, filled from a column of the file.
type Field struct {
	Column   string       `json:"column"`
	Name     string       `json:"name"`
	Type     schema.Type  `json:"type"`
	Required bool         `json:"required"`
	Unique   bool         `json:"unique"`
	Shape    schema.Shape `json:"shape"`
	SRID     *float64     `json:"srid"`
}

// Request is the table asked, made from a version of the schema.
type Request struct {
	Version  int
	Name     string
	Fields   []Field
	LeaveOut bool // whether the rows refused are left out, rather than failing the copy
}

// Started is the table created, whose copy is under way.
type Started struct {
	Version int    `json:"version"`
	Table   string `json:"table"`
}

// Files reads the data files.
type Files interface {
	Columns(ctx context.Context, src datafile.Source, tried map[string]schema.Type) (datafile.Table, error)
	Stream(ctx context.Context, src datafile.Source, wanted []datafile.Wanted,
		visit func(rank int64, values []any) error) error
}

// Storage creates the table and writes its records.
type Storage interface {
	Draft(ctx context.Context, change store.SchemaChange) (*store.Draft, error)
	Change(ctx context.Context, change store.SchemaChange) (int, error)
	Write(ctx context.Context, fn func(*store.Tx) error) error
	EndCopy(ctx context.Context) error
	RemoveUnfinishedCopy(ctx context.Context) error
}

// Jobs runs the copy.
type Jobs interface {
	Running(name string) bool
	StartRecorded(name string, by store.JobStarter, run func(context.Context, *jobs.Run) error) error
}

// Copier makes tables of data files.
type Copier struct {
	files   Files
	storage Storage
	jobs    Jobs
	room    datafile.Room
}

// New creates a copier; room refuses what the disk has no place for.
func New(files Files, storage Storage, running Jobs, room datafile.Room) *Copier {
	return &Copier{files: files, storage: storage, jobs: running, room: room}
}
