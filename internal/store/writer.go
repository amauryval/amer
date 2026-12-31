package store

import (
	"context"
	"database/sql"
	"fmt"
	"runtime/debug"
	"time"

	"modernc.org/sqlite"
)

const maxGroup = 100

type request struct {
	submitted time.Time
	fn        func(*Tx) error
	author    author
	done      chan outcome
}

type outcome struct {
	wait    time.Duration
	changes []Change
	touched map[string]bool
	err     error
}

// Write runs fn in the writer's transaction and returns once it is committed; ctx only bounds the
// wait for room in the queue. It must not be called from within fn or a before hook. The hooks are
// told as the author who sends the request behind ctx.
func (s *Store) Write(ctx context.Context, fn func(*Tx) error) error {
	r := &request{submitted: time.Now(), fn: fn, author: s.authorOf(ctx), done: make(chan outcome, 1)}
	if err := send(ctx, s, s.queue, r); err != nil {
		return err
	}
	result := <-r.done
	if result.err != nil {
		return result.err
	}
	if s.listener != nil && len(result.touched) > 0 {
		s.listener.Written(result.touched)
	}
	s.runAfter(context.WithoutCancel(ctx), result.changes)
	return nil
}

// onWriter runs job on the writer's goroutine, between two groups, and returns once it has run.
func (s *Store) onWriter(ctx context.Context, job func(context.Context)) error {
	done := make(chan struct{})
	run := func() {
		defer close(done)
		job(context.WithoutCancel(ctx))
	}
	if err := send(ctx, s, s.jobs, run); err != nil {
		return err
	}
	<-done
	return nil
}

func send[T any](ctx context.Context, s *Store, queue chan<- T, value T) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.isClosing() {
		return ErrClosed
	}
	select {
	case queue <- value:
		return nil
	default:
	}
	select {
	case queue <- value:
		return nil
	case <-s.closing:
		return ErrClosed
	case <-ctx.Done():
		return fmt.Errorf("wait for the writer: %w", ctx.Err())
	}
}

func (s *Store) run() {
	defer close(s.stopped)
	due := time.NewTicker(usesEvery)
	defer due.Stop()
	for {
		s.runJobs()
		select {
		case job := <-s.jobs:
			job()
		case <-due.C:
			s.writeUses()
		case first, open := <-s.queue:
			// A job waiting goes first: the writes queued with it see what it leaves.
			s.runJobs()
			if !open {
				s.writeUses()
				return
			}
			s.commitGroup(s.gather(first))
		}
	}
}

func (s *Store) runJobs() {
	for {
		select {
		case job := <-s.jobs:
			job()
		default:
			return
		}
	}
}

func (s *Store) gather(first *request) []*request {
	group := []*request{first}
	for len(group) < maxGroup {
		select {
		case r, ok := <-s.queue:
			if !ok {
				return group
			}
			group = append(group, r)
		default:
			return group
		}
	}
	return group
}

func (s *Store) commitGroup(group []*request) {
	outcomes := make([]outcome, len(group))
	latency, err := s.transact(group, outcomes)
	if err != nil {
		rollback(s.writer)
		s.logger.Error("commit group failed", "requests", len(group), "error", err)
		for i := range outcomes {
			outcomes[i] = outcome{err: statementError("commit group", err)}
		}
	} else {
		s.stats.record(countApplied(outcomes), latency)
		s.stats.recordWaits(outcomes)
	}
	for i, r := range group {
		r.done <- outcomes[i]
	}
}

func countApplied(outcomes []outcome) int {
	applied := 0
	for _, o := range outcomes {
		if o.err == nil {
			applied++
		}
	}
	return applied
}

// transact fills the outcomes of a group; its error fails every request of it.
func (s *Store) transact(group []*request, outcomes []outcome) (time.Duration, error) {
	ctx := context.Background()
	if _, err := s.writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	for i, r := range group {
		wait := time.Since(r.submitted)
		result, err := s.serve(ctx, r)
		if err != nil {
			return 0, err
		}
		result.wait = wait
		outcomes[i] = result
	}
	start := time.Now()
	if err := s.guard.commit(ctx, s.writer); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return time.Since(start), nil
}

func (s *Store) serve(ctx context.Context, r *request) (outcome, error) {
	if _, err := s.writer.ExecContext(ctx, "SAVEPOINT request"); err != nil {
		return outcome{}, fmt.Errorf("savepoint: %w", err)
	}
	tx := &Tx{store: s, conn: s.writer, catalog: s.catalog.Load(), author: r.author}
	err := s.call(tx, r.fn)
	tx.close()
	if tx.broken != nil {
		return outcome{}, tx.broken
	}
	if err == nil {
		err = checkDeferred(s.writer)
	}
	result := outcome{changes: tx.changes, touched: tx.touched}
	if err != nil {
		result = outcome{err: err}
		if _, err := s.writer.ExecContext(ctx, "ROLLBACK TO request"); err != nil {
			return outcome{}, fmt.Errorf("roll back a request: %w", err)
		}
	}
	if _, err := s.writer.ExecContext(ctx, "RELEASE request"); err != nil {
		return outcome{}, fmt.Errorf("release a request: %w", err)
	}
	return result, nil
}

func (s *Store) call(tx *Tx, fn func(*Tx) error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			s.logger.Error("write panicked", "panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("write function panicked: %v", p)
		}
	}()
	return fn(tx)
}

// checkDeferred fails a request leaving a deferred foreign key broken, which would fail the commit
// of the whole group.
func checkDeferred(conn *sql.Conn) error {
	var broken int
	err := conn.Raw(func(driverConn any) error {
		status, ok := driverConn.(sqlite.DBStatus)
		if !ok {
			return fmt.Errorf("the driver offers no status")
		}
		var err error
		broken, _, err = status.Status(sqlite.DBStatusDeferredFKs, false)
		return err
	})
	if err != nil {
		return fmt.Errorf("check the deferred foreign keys: %w", err)
	}
	if broken != 0 {
		return fmt.Errorf("%w: a foreign key points at nothing", ErrConstraint)
	}
	return nil
}
