package demo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/duck"
)

const (
	historyLoans  = 100_000
	historyDays   = 3653
	readingPoints = 60
	districtCount = 6
)

// loanHistoryParquet is the loans of the ten years up to now, the oldest first.
func loanHistoryParquet(ctx context.Context, now time.Time) ([]byte, error) {
	var names []string
	for _, name := range genreNames() {
		names = append(names, duck.Literal(name))
	}
	return writeParquet(ctx, fmt.Sprintf(`SELECT i + 1 AS numero,
		DATE %s - CAST((%d - 1 - i) * %d // %d AS INTEGER) AS emprunte_le,
		[%s][CAST(hash('genre' || i) %% %d AS BIGINT) + 1] AS genre,
		CAST(1 + hash('duree' || i) %% 60 AS INTEGER) AS duree_jours,
		hash('prolonge' || i) %% 5 = 0 AS prolonge,
		CASE WHEN hash('penalite' || i) %% 12 = 0
			THEN CAST(1 + hash('montant' || i) %% 40 AS DOUBLE) / 4 END AS penalite
		FROM range(%[2]d) AS ranks(i)`,
		duck.Literal(now.Format(time.DateOnly)), historyLoans, historyDays, historyLoans,
		strings.Join(names, ", "), len(names)))
}

// readingPointsParquet is a GeoParquet of the places to read around the libraries.
func readingPointsParquet(ctx context.Context, _ time.Time) ([]byte, error) {
	var rows []string
	add := func(name, kind, shape string) {
		rows = append(rows, fmt.Sprintf("(%s, %s, %s)", duck.Literal(name), duck.Literal(kind), duck.Literal(shape)))
	}
	for i := range readingPoints {
		kind, name := "boîte à livres", "Boîte à livres"
		if i%3 == 2 {
			kind, name = "arrêt du bibliobus", "Arrêt du bibliobus"
		}
		add(fmt.Sprintf("%s n° %d", name, i+1), kind, fmt.Sprintf("POINT(%.4f %.4f)",
			0.225+float64((i*37)%readingPoints)*0.0052, 46.525+float64((i*23)%readingPoints)*0.0019))
	}
	for i := range districtCount {
		x, y := 0.27+float64(i%3)*0.11, 46.555+float64(i/3)*0.05
		add(fmt.Sprintf("Quartier desservi n° %d", i+1), "quartier desservi", fmt.Sprintf(
			"POLYGON((%.4f %.4f, %.4f %.4f, %.4f %.4f, %.4f %.4f, %.4f %.4f, %.4f %.4f))",
			x-0.02, y-0.008, x+0.012, y-0.012, x+0.024, y+0.002, x+0.006, y+0.013, x-0.018, y+0.009,
			x-0.02, y-0.008))
	}
	return writeParquet(ctx, "SELECT nom, type, CAST(forme AS GEOMETRY) AS geometrie FROM (VALUES "+
		strings.Join(rows, ", ")+") AS places(nom, type, forme)")
}

// writeParquet has DuckDB write the rows of a query, in a directory removed once read.
func writeParquet(ctx context.Context, query string) (_ []byte, err error) {
	dir, err := os.MkdirTemp("", "amer-demo-*")
	if err != nil {
		return nil, fmt.Errorf("make a temporary directory: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	engine := duck.New(duck.Options{
		Extensions: dir, Temporary: dir, Memory: "256MB", Threads: 2, Connections: 1,
		Settings: []string{"SET allowed_directories = [" + duck.Literal(dir+string(filepath.Separator)) + "]"},
	}, slog.New(slog.DiscardHandler))
	defer func() { err = errors.Join(err, engine.Close()) }()
	db, err := engine.Open(ctx, ctx)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "rows.parquet")
	if _, err := db.ExecContext(ctx, "COPY ("+query+") TO "+duck.Literal(path)+" (FORMAT parquet)"); err != nil {
		return nil, fmt.Errorf("write a Parquet: %w", err)
	}
	return os.ReadFile(path)
}
