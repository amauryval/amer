package tablecopy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

var (
	errNoRoom = errors.New("no room on the disk")
	errStream = errors.New("the file cannot be read")
	errChange = errors.New("the schema refuses the table")
	errStart  = errors.New("the run cannot be recorded")
	errRemove = errors.New("the unfinished copy cannot be removed")
)

var (
	quiet       = slog.New(slog.NewTextHandler(io.Discard, nil))
	fileSource  = datafile.Source{Content: "c1", Digest: "d1", Type: "text/csv"}
	columnTitle = datafile.Column{Name: "title", Type: schema.Text, Found: schema.Text}
	columnCount = datafile.Column{Name: "count", Type: schema.Integer, Found: schema.Integer}
	columnPlace = datafile.Column{Name: "place", Type: schema.Geometry, Found: schema.Geometry,
		SRID: json.RawMessage("4326")}
	fileColumns = []datafile.Column{columnTitle, columnCount, columnPlace}
	fieldTitle  = Field{Column: "title", Name: "title", Type: schema.Text}
	fieldCount  = Field{Column: "count", Name: "count", Type: schema.Integer}
	fieldPlace  = Field{Column: "place", Name: "place", Type: schema.Geometry, Shape: schema.PointShape}
)

type fakeFiles struct {
	table     datafile.Table
	rows      []map[string]any
	before    func(rank int64)
	streamErr error
}

func setupFiles(rows ...map[string]any) *fakeFiles {
	return &fakeFiles{table: datafile.Table{Columns: fileColumns, Rows: int64(len(rows))}, rows: rows}
}

func (f *fakeFiles) Columns(context.Context, datafile.Source, map[string]schema.Type) (datafile.Table, error) {
	return f.table, nil
}

func (f *fakeFiles) Stream(ctx context.Context, _ datafile.Source, wanted []datafile.Wanted,
	visit func(rank int64, values []any) error) error {
	for i, row := range f.rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if f.before != nil {
			f.before(int64(i + 1))
		}
		values := make([]any, len(wanted))
		for j, w := range wanted {
			values[j] = row[w.Column]
		}
		if err := visit(int64(i+1), values); err != nil {
			return err
		}
	}
	return f.streamErr
}

type flakyStore struct {
	*store.Store
	changeErr error
	removeErr error
	startErr  error
	changes   int
}

func (f *flakyStore) Change(ctx context.Context, change store.SchemaChange) (int, error) {
	f.changes++
	if f.changeErr != nil {
		return 0, f.changeErr
	}
	return f.Store.Change(ctx, change)
}

func (f *flakyStore) RemoveUnfinishedCopy(ctx context.Context) error {
	if f.removeErr != nil {
		return f.removeErr
	}
	return f.Store.RemoveUnfinishedCopy(ctx)
}

func (f *flakyStore) StartJobRun(ctx context.Context, run store.JobRecord) error {
	if f.startErr != nil {
		return f.startErr
	}
	return f.Store.StartJobRun(ctx, run)
}

func setupStore(t *testing.T) *flakyStore {
	t.Helper()
	s, err := store.Open(context.Background(), store.Options{Dir: t.TempDir(), Logger: quiet})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return &flakyStore{Store: s}
}

func setupRoom(failAt int) datafile.Room {
	calls := 0
	return func(int64) (func(), error) {
		calls++
		if calls == failAt {
			return nil, errNoRoom
		}
		return func() {}, nil
	}
}

func setupCopier(t *testing.T, st *flakyStore, files *fakeFiles, roomFailAt int) (*Copier, *jobs.Scheduler) {
	t.Helper()
	sched, err := jobs.Open(context.Background(), st,
		map[string]jobs.Job{jobs.TableJob: {Name: jobs.TableJob}}, quiet)
	require.NoError(t, err)
	t.Cleanup(func() { sched.Stop(time.Minute) })
	return New(files, st, sched, setupRoom(roomFailAt)), sched
}

func setupRequest(st *flakyStore, name string, fields ...Field) Request {
	_, version := st.Current()
	return Request{Version: version, Name: name, Fields: fields}
}

func setupTable(t *testing.T, st *flakyStore, name string, copying bool) {
	t.Helper()
	_, version := st.Current()
	_, err := st.Store.Change(context.Background(), store.SchemaChange{Version: version, Copy: copying,
		Change: schema.Change{Table: name, Put: &schema.Definition{
			Fields:  []schema.FieldDefinition{{Name: "title", Type: schema.Text}},
			Indexes: []schema.IndexDefinition{}}}})
	require.NoError(t, err)
}

func openDefinition() *schema.Definition {
	return &schema.Definition{
		Fields:  []schema.FieldDefinition{{Name: "title", Type: schema.Text}, {Name: "count", Type: schema.Integer}},
		Indexes: []schema.IndexDefinition{},
		API:     true,
	}
}

func tableOf(st *flakyStore, name string) *schema.Table {
	sch, _ := st.Current()
	return sch.Tables[name]
}

func valuesOf(t *testing.T, st *flakyStore, table, column string) []any {
	t.Helper()
	rows, err := st.Query(context.Background(), "SELECT "+column+" FROM "+table+" ORDER BY rowid")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var values []any
	for rows.Next() {
		var value any
		require.NoError(t, rows.Scan(&value))
		values = append(values, value)
	}
	require.NoError(t, rows.Err())
	return values
}

func waitRun(t *testing.T, st *flakyStore) store.JobRecord {
	t.Helper()
	var run store.JobRecord
	require.Eventually(t, func() bool {
		runs, err := st.JobRuns(context.Background())
		if err != nil || len(runs) == 0 || runs[0].State == store.JobRunning {
			return false
		}
		run = runs[0]
		return true
	}, 10*time.Second, time.Millisecond)
	return run
}
