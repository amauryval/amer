package amer

import (
	"context"
	"database/sql"

	"github.com/amauryval/amer/internal/analysis"
)

// Analysis is a question to DuckDB over records and data files.
type Analysis = analysis.Analysis

// Source is what a name of an Analysis reads, made by Records or DataFile.
type Source = analysis.Source

// The failures of an Analyze, beside ErrClosed and ErrNotFound for a file there is not.
var (
	// ErrQuestion is a question of an Analysis, or of one of its sources, that is refused.
	ErrQuestion = analysis.ErrQuestion
	// ErrUnreadableFile is a file of an Analysis that cannot be read as a table.
	ErrUnreadableFile = analysis.ErrUnreadable
	// ErrAnalysisUnavailable says DuckDB, or its extension over geometries, cannot be opened.
	ErrAnalysisUnavailable = analysis.ErrUnavailable
)

// Records is the source of the records a question to SQLite chooses, as App.Query.
func Records(query string, args ...any) Source {
	return analysis.Records(query, args...)
}

// DataFile is the source of a CSV, a Parquet or a GeoParquet the instance keeps.
func DataFile(id string) Source {
	return analysis.DataFile(id)
}

// Analyze asks DuckDB and gives read the rows, open during the call alone; read must not call Analyze.
// Neither the question nor a projection in it may come from a visitor.
// It returns ErrClosed while the instance is not running.
func (a *App) Analyze(ctx context.Context, asked Analysis, read func(*sql.Rows) error) error {
	analyzer := a.analyzer.Load()
	if analyzer == nil {
		return ErrClosed
	}
	return analyzer.Analyze(ctx, asked, read)
}
