package export

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const (
	memoryLimit = "256MB"
	// roomStep is the room of the disk taken at a time.
	roomStep = 64 << 20
	staged   = "records"
)

// ErrUnavailable says no Parquet with a geometry can be made: the extension is missing.
var ErrUnavailable = errors.New("the Parquet export is unavailable")

// Room holds room on the disk until release is called, and refuses what it has not.
type Room = func(size int64) (release func(), err error)

// Maker makes the Parquet files, in a directory of its own.
type Maker struct {
	dir            string
	room           Room
	plain, spatial *duck.Engine
}

// NewMaker creates a maker keeping its files in a directory of dir, emptied of what a stop left.
// Nothing is opened before the first file.
func NewMaker(dir string, room Room, logger *slog.Logger) (*Maker, error) {
	own := filepath.Join(dir, "export")
	if err := os.RemoveAll(own); err != nil {
		return nil, fmt.Errorf("remove the exports left: %w", err)
	}
	options := duck.Options{
		Extensions:  filepath.Join(dir, "extensions"),
		Temporary:   filepath.Join(own, "tmp"),
		Memory:      memoryLimit,
		Threads:     max(1, runtime.NumCPU()/2),
		Connections: 1,
		Settings: []string{
			"SET allowed_directories = [" + duck.Literal(own+string(filepath.Separator)) + "]",
			"SET TimeZone = 'UTC'",
		},
	}
	m := &Maker{dir: own, room: room, plain: duck.New(options, logger)}
	options.Spatial, options.Unavailable = true, ErrUnavailable
	options.Warning = "The geometries cannot be exported in Parquet: the spatial extension cannot be loaded"
	m.spatial = duck.New(options, logger)
	return m, nil
}

// Close releases DuckDB.
func (m *Maker) Close() error {
	return errors.Join(m.plain.Close(), m.spatial.Close())
}

func (m *Maker) engine(s *Sheet) *duck.Engine {
	if s.Geospatial() {
		return m.spatial
	}
	return m.plain
}

// Check tells, before anything is made, whether DuckDB and the disk can make the file.
func (m *Maker) Check(ctx context.Context, s *Sheet) error {
	if _, err := m.engine(s).Open(ctx, context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("open DuckDB: %w", err)
	}
	release, err := m.room(roomStep)
	if err != nil {
		return err
	}
	release()
	return nil
}

// File is a Parquet made, removed and its room given back once closed.
type File struct {
	*os.File
	Size     int64
	dir      string
	releases []func()
	bytes    int64
}

// Close removes the file.
func (f *File) Close() error {
	var err error
	if f.File != nil {
		err = f.File.Close()
	}
	err = errors.Join(err, os.RemoveAll(f.dir))
	for _, release := range f.releases {
		release()
	}
	return err
}

// grow takes room for what is written: as much for what DuckDB spills as for the file.
func (f *File) grow(room Room, size int) error {
	f.bytes += int64(size)
	for int64(len(f.releases))*roomStep <= 2*f.bytes {
		release, err := room(roomStep)
		if err != nil {
			return err
		}
		f.releases = append(f.releases, release)
	}
	return nil
}

// Make writes the sheet in a temporary file, which the caller closes.
func (m *Maker) Make(ctx context.Context, s *Sheet, rows Rows) (_ *File, err error) {
	if err := os.MkdirAll(m.dir, 0o750); err != nil {
		return nil, fmt.Errorf("create the directory of the exports: %w", err)
	}
	dir, err := os.MkdirTemp(m.dir, "parquet-*")
	if err != nil {
		return nil, fmt.Errorf("create the directory of an export: %w", err)
	}
	file := &File{dir: dir}
	defer func() {
		if err != nil {
			err = errors.Join(err, file.Close())
		}
	}()
	path := filepath.Join(dir, "rows.parquet")
	if err := m.write(ctx, s, rows, file, path); err != nil {
		return nil, err
	}
	if file.File, err = os.Open(path); err != nil {
		return nil, fmt.Errorf("open the export: %w", err)
	}
	written, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("measure the export: %w", err)
	}
	file.Size = written.Size()
	return file, nil
}

func (m *Maker) write(ctx context.Context, s *Sheet, rows Rows, file *File, path string) (err error) {
	if err := file.grow(m.room, 0); err != nil {
		return err
	}
	db, err := m.engine(s).Fresh(ctx, filepath.Join(file.dir, "spill"), nil)
	if err != nil {
		return fmt.Errorf("open DuckDB: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("take a connection of DuckDB: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	columns, selected := layout(s.columns, s.srid)
	if _, err := conn.ExecContext(ctx, "CREATE TEMP TABLE "+staged+" ("+columns+")"); err != nil {
		return fmt.Errorf("make room for the records: %w", err)
	}
	if err := m.stage(ctx, conn, s, rows, file); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, "COPY (SELECT "+selected+" FROM "+staged+") TO "+duck.Literal(path)+
		" (FORMAT parquet)")
	if err != nil {
		return fmt.Errorf("write the Parquet: %w", err)
	}
	return nil
}

// layout gives the columns the records are staged in, and what of them the file selects.
func layout(columns []rules.ExportColumn, srid int) (staging, selected string) {
	kept, read := make([]string, len(columns)), make([]string, len(columns))
	for i, column := range columns {
		name := "c" + strconv.Itoa(i)
		kind, value := "VARCHAR", name
		switch column.Field.Type {
		case schema.Integer:
			kind = "BIGINT"
		case schema.Decimal:
			kind = "DOUBLE"
		case schema.Boolean:
			kind = "BOOLEAN"
		case schema.Date:
			value = "CAST(" + name + " AS DATE)"
		case schema.Instant:
			value = "CAST(" + name + " AS TIMESTAMPTZ)"
		case schema.JSON, schema.Relations, schema.Files:
			value = "CAST(" + name + " AS JSON)"
		case schema.Geometry:
			own := srid
			if own == 0 {
				own = column.Field.SRID
			}
			value = "ST_SetCRS(ST_GeomFromGeoJSON(" + name + "), 'EPSG:" + strconv.Itoa(own) + "')"
		}
		kept[i], read[i] = name+" "+kind, value+" AS "+duck.Identifier(column.Name)
	}
	return strings.Join(kept, ", "), strings.Join(read, ", ")
}

func (m *Maker) stage(ctx context.Context, conn *sql.Conn, s *Sheet, rows Rows, file *File) error {
	return conn.Raw(func(raw any) (err error) {
		connection, ok := raw.(driver.Conn)
		if !ok {
			return errors.New("not a connection of DuckDB")
		}
		appender, err := duckdb.NewAppender(connection, "temp", "main", staged)
		if err != nil {
			return fmt.Errorf("append the records: %w", err)
		}
		defer func() { err = errors.Join(err, appender.Close()) }()
		row := make([]driver.Value, len(s.columns))
		return s.each(ctx, rows, func(values []any) error {
			size, err := appendable(s.columns, values, row)
			if err != nil {
				return err
			}
			if err := file.grow(m.room, size); err != nil {
				return err
			}
			return appender.AppendRow(row...)
		})
	})
}

// appendable writes into row the values as the staging columns take them, and gives their size.
func appendable(columns []rules.ExportColumn, values []any, row []driver.Value) (size int, _ error) {
	for i, value := range values {
		switch v := value.(type) {
		case []string, json.RawMessage:
			content, err := encoded(v)
			if err != nil {
				return 0, err
			}
			value = string(content)
		case int64:
			if columns[i].Field.Type == schema.Decimal {
				value = float64(v)
			}
		}
		if text, ok := value.(string); ok {
			size += len(text)
		}
		size += 8
		row[i] = value
	}
	return size, nil
}
