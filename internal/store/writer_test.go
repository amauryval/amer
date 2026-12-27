package store

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupHeldWriter(t *testing.T, s *Store) func() error {
	t.Helper()
	started, done := make(chan struct{}), make(chan error, 1)
	gate := make(chan struct{})
	open := sync.OnceFunc(func() { close(gate) })
	t.Cleanup(open)
	go func() {
		done <- s.Write(context.Background(), func(*Tx) error {
			close(started)
			<-gate
			return nil
		})
	}()
	<-started
	return func() error {
		open()
		return <-done
	}
}

func setupCreateFns(n int) []func(*Tx) error {
	fns := make([]func(*Tx) error, n)
	for i := range fns {
		fns[i] = func(tx *Tx) error {
			_, err := tx.Create("items", Record{"title": "queued"})
			return err
		}
	}
	return fns
}

func setupQueued(t *testing.T, s *Store, fns ...func(*Tx) error) func() []error {
	t.Helper()
	errs := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = s.Write(context.Background(), fn)
		}()
	}
	require.Eventually(t, func() bool {
		return len(s.queue) == min(len(fns), queueCapacity)
	}, 5*time.Second, time.Millisecond)
	return func() []error {
		wg.Wait()
		return errs
	}
}

func Test_Writer_FailedRequest(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	release := setupHeldWriter(t, s)
	wait := setupQueued(t, s,
		func(tx *Tx) error { _, err := tx.Create("items", Record{"title": "a"}); return err },
		func(*Tx) error { return errors.New("refused") },
		func(tx *Tx) error { _, err := tx.Create("items", Record{"title": "c"}); return err },
	)
	require.NoError(t, release())
	errs := wait()
	assert.NoError(t, errs[0])
	assert.ErrorContains(t, errs[1], "refused")
	assert.NoError(t, errs[2])
	assert.Equal(t, 2, setupCount(t, s, "SELECT count(*) FROM items"))
}

func Test_Writer_Saturated(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	release := setupHeldWriter(t, s)
	wait := setupQueued(t, s, setupCreateFns(250)...)
	assert.Equal(t, queueCapacity, len(s.queue))
	require.NoError(t, release())
	for _, err := range wait() {
		assert.NoError(t, err)
	}
	status, err := s.Status(context.Background())
	require.NoError(t, err)
	assert.Equal(t, uint64(251), status.Writes)
	assert.GreaterOrEqual(t, status.Groups, uint64(3))
	assert.Equal(t, 250, setupCount(t, s, "SELECT count(*) FROM items"))
}

func Test_Writer_Panic(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	err := s.Write(context.Background(), func(*Tx) error { panic("boom") })
	assert.ErrorContains(t, err, "panicked")
	setupCreate(t, s, "items", Record{"title": "a"})
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM items"))
}

func Test_Tx_Kept(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	var kept *Tx
	setupWrite(t, s, func(tx *Tx) error {
		kept = tx
		return nil
	})
	_, err := kept.Create("items", Record{"title": "a"})
	assert.ErrorContains(t, err, "transaction already ended")
	_, err = kept.Get("items", testAbsent)
	assert.ErrorContains(t, err, "transaction already ended")
}

func Test_Writer_GroupFails(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupSeries(setupTable("codes", "code TEXT", "other TEXT")+
		";\nCREATE TRIGGER codes_once BEFORE INSERT ON codes WHEN EXISTS (SELECT 1 FROM codes WHERE code = NEW.code) "+
		"BEGIN SELECT RAISE(ROLLBACK, 'taken'); END")))
	release := setupHeldWriter(t, s)
	create := func(code string) func(*Tx) error {
		return func(tx *Tx) error { _, err := tx.Create("codes", Record{"code": code, "other": "o"}); return err }
	}
	wait := setupQueued(t, s,
		func(tx *Tx) error {
			if _, err := tx.Create("codes", Record{"code": "x", "other": "o"}); err != nil {
				return err
			}
			_, _ = tx.Create("codes", Record{"code": "x", "other": "o"})
			return nil
		},
		create("y"),
		create("z"),
	)
	require.NoError(t, release())
	for _, err := range wait() {
		assert.Error(t, err)
	}
	assert.Zero(t, setupCount(t, s, "SELECT count(*) FROM codes"))
	setupCreate(t, s, "codes", Record{"code": "x", "other": "o"})
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM codes"))
}

func Test_Writer_Context(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	release := setupHeldWriter(t, s)
	wait := setupQueued(t, s, setupCreateFns(queueCapacity)...)

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	var ran atomic.Bool
	err := s.Write(cancelled, func(*Tx) error {
		ran.Store(true)
		return nil
	})
	assert.ErrorIs(t, err, context.Canceled)
	require.NoError(t, release())
	for _, err := range wait() {
		assert.NoError(t, err)
	}
	assert.False(t, ran.Load())

	accepted, cancelAccepted := context.WithCancel(context.Background())
	err = s.Write(accepted, func(tx *Tx) error {
		cancelAccepted()
		_, err := tx.Create("items", Record{"title": "late"})
		return err
	})
	require.NoError(t, err)
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM items WHERE title = 'late'"))
}

func Test_Store_CloseUnderLoad(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupOptions(dir, setupItemsSeries()))
	const clients = 50
	answered := make([][]string, clients)
	failures := make([]error, clients)
	var count atomic.Int64
	var wg sync.WaitGroup
	for i := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				var id string
				err := s.Write(context.Background(), func(tx *Tx) error {
					record, err := tx.Create("items", Record{"title": "load"})
					if err != nil {
						return err
					}
					id = record[columnID].(string)
					return nil
				})
				if err != nil {
					failures[i] = err
					return
				}
				answered[i] = append(answered[i], id)
				count.Add(1)
			}
		}()
	}
	require.Eventually(t, func() bool { return count.Load() >= 200 }, 10*time.Second, time.Millisecond)
	first := s.Close()
	require.NoError(t, first)
	assert.Equal(t, first, s.Close())
	wg.Wait()

	var ids []string
	for i := range clients {
		assert.ErrorIs(t, failures[i], ErrClosed)
		ids = append(ids, answered[i]...)
	}
	reopened := setupStore(t, setupOptions(dir, setupItemsSeries()))
	stored := setupIDs(t, reopened, "SELECT id FROM items")
	assert.Len(t, stored, len(ids))
	for _, id := range ids {
		assert.True(t, stored[id], id)
	}
}

func Test_Store_Closed(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	setupCreate(t, s, "items", Record{"title": "a"})
	require.NoError(t, s.Close())
	assert.ErrorIs(t, s.Write(context.Background(), func(*Tx) error { return nil }), ErrClosed)
	_, err := s.Query(context.Background(), "SELECT 1")
	assert.ErrorIs(t, err, ErrClosed)
	_, err = s.Status(context.Background())
	assert.ErrorIs(t, err, ErrClosed)
}

func Test_Store_Query(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	setupCreate(t, s, "items", Record{"title": "a"})
	rows, err := s.Query(context.Background(), "DELETE FROM items")
	if err == nil {
		_ = rows.Next()
		err = rows.Err()
		_ = rows.Close()
	}
	assert.Error(t, err)
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM items"))
}
