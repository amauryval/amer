package tablecopy

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

const (
	batchRows = 1000
	// What a row and one of its values take in the database, roughly, their texts aside.
	rowBytes   = 200
	valueBytes = 40

	stepReading = "reading"
	stepCopying = "copying"
	stepCopied  = "copied"
)

var errNotCreated = errors.New("the table was not created")

// Copy creates the table asked and starts the copy of the rows of the file into it.
func (c *Copier) Copy(ctx context.Context, src datafile.Source, req Request) (Started, error) {
	// Asked first so that a file is not read in vain; StartRecorded alone decides.
	if c.jobs.Running(jobs.TableJob) {
		return Started{}, jobs.ErrRunning
	}
	p, err := c.ready(ctx, src, req)
	if err != nil {
		return Started{}, err
	}
	// The table is created only once the run that fills or removes it is sure to be called.
	created := make(chan bool, 1)
	err = c.jobs.StartRecorded(jobs.TableJob, store.StartedByAdministrator,
		func(ctx context.Context, run *jobs.Run) error {
			return c.fill(ctx, run, p, req.LeaveOut, <-created)
		})
	if err != nil {
		return Started{}, err
	}
	made := false
	defer func() { created <- made }()
	// One copy runs at a time: a table still marked as being copied is what a failed removal left.
	if err := c.storage.RemoveUnfinishedCopy(context.WithoutCancel(ctx)); err != nil {
		return Started{}, err
	}
	version, err := c.storage.Change(context.WithoutCancel(ctx), p.change)
	if err != nil {
		return Started{}, err
	}
	made = true
	return Started{Version: version, Table: req.Name}, nil
}

// ready is the plan of a copy that may start: no row refused unless left out, and room on the disk.
func (c *Copier) ready(ctx context.Context, src datafile.Source, req Request) (*plan, error) {
	p, err := c.prepare(ctx, src, req)
	if err != nil {
		return nil, err
	}
	if !req.LeaveOut {
		report, err := c.examine(ctx, p)
		if err != nil {
			return nil, err
		}
		if report.Refused > 0 {
			return nil, &RefusedError{Rows: report.Refused}
		}
	}
	release, err := c.room(p.rows * int64(rowBytes+valueBytes*len(p.fields)))
	if err != nil {
		return nil, err
	}
	release()
	return p, nil
}

// filling is one copy under way.
type filling struct {
	copier          *Copier
	run             *jobs.Run
	plan            *plan
	leaveOut        bool
	batch           []store.Record
	size            int64
	handled, copied int64
}

// fill is the job: the table stays only when every row of the file has been seen to.
func (c *Copier) fill(ctx context.Context, run *jobs.Run, p *plan, leaveOut, created bool) (err error) {
	whole := false
	defer func() {
		if !whole {
			err = errors.Join(err, c.storage.RemoveUnfinishedCopy(context.WithoutCancel(ctx)))
		}
	}()
	if !created {
		return errNotCreated
	}
	run.Tell(stepReading, 0, p.rows)
	f := &filling{copier: c, run: run, plan: p, leaveOut: leaveOut}
	err = c.files.Stream(ctx, p.src, p.wanted(), func(_ int64, values []any) error {
		return f.add(ctx, values)
	})
	if err == nil {
		err = f.write(ctx)
	}
	if err == nil && !jobs.Finish(ctx) {
		err = context.Canceled
	}
	if err == nil {
		err = c.storage.EndCopy(context.WithoutCancel(ctx))
	}
	if err != nil {
		return err
	}
	whole = true
	run.Tell(stepCopied, f.copied, p.rows)
	return nil
}

func (f *filling) add(ctx context.Context, values []any) error {
	f.batch = append(f.batch, f.plan.record(values))
	f.size += rowBytes + sizeOf(values)
	if len(f.batch) < batchRows {
		return nil
	}
	return f.write(ctx)
}

// write puts the rows gathered in one request of the writer, so that other writes go between two.
func (f *filling) write(ctx context.Context) error {
	if len(f.batch) == 0 || ctx.Err() != nil {
		return ctx.Err()
	}
	release, err := f.copier.room(f.size)
	if err != nil {
		return err
	}
	defer release()
	var added int64
	err = f.copier.storage.Write(ctx, func(tx *store.Tx) (err error) {
		added, err = f.create(tx)
		return err
	})
	if err != nil {
		return err
	}
	f.copied += added
	f.handled += int64(len(f.batch))
	f.batch, f.size = f.batch[:0], 0
	f.run.Tell(stepCopying, f.handled, f.plan.rows)
	return nil
}

// create adds the rows of the batch, a refused one being left out alone or ending the copy.
func (f *filling) create(tx *store.Tx) (int64, error) {
	var added int64
	for _, record := range f.batch {
		_, err := tx.Create(f.plan.change.Table, record)
		var invalid *store.InvalidError
		switch {
		case err == nil:
			added++
		case !f.leaveOut || !errors.As(err, &invalid):
			return 0, err
		}
	}
	return added, nil
}

// sizeOf is what the values of a row take, each counted three times for its indexes and the journal.
func sizeOf(values []any) int64 {
	var size int64
	for _, value := range values {
		length := 0
		switch v := value.(type) {
		case string:
			length = len(v)
		case json.RawMessage:
			length = len(v)
		}
		size += int64(valueBytes + 3*length)
	}
	return size
}
