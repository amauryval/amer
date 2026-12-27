package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const concurrentWait = 10 * time.Second

func setupBlockedWrite(tb testing.TB, s *Store) func() {
	tb.Helper()
	started := make(chan struct{})
	gate := make(chan struct{})
	release := sync.OnceFunc(func() { close(gate) })
	go func() {
		_ = s.Write(context.Background(), func(*Tx) error {
			close(started)
			<-gate
			return nil
		})
	}()
	<-started
	tb.Cleanup(release)
	return release
}

func Test_Store_Change_Queued(t *testing.T) {
	cases := []struct {
		name    string
		change  func(version int) SchemaChange
		table   string
		wantErr error
	}{
		{name: "a write queued while a creation waits sees the new table",
			change: func(version int) SchemaChange { return setupPut(t, version, "parents", fieldTitle) }, table: "parents"},
		{name: "a write queued while a drop waits finds no table",
			change: func(version int) SchemaChange { return setupDrop(version, "items") }, table: "items", wantErr: ErrUnknownTable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, s := setupItemsStore(t)
			change := c.change(setupVersion(t, s))
			release := setupBlockedWrite(t, s)

			changed := make(chan error, 1)
			go func() {
				_, err := s.Change(context.Background(), change)
				changed <- err
			}()
			require.Eventually(t, func() bool { return len(s.jobs) == 1 }, concurrentWait, time.Millisecond)
			written := make(chan error, 1)
			go func() {
				written <- s.Write(context.Background(), func(tx *Tx) error {
					_, err := tx.Create(c.table, Record{"title": "x"})
					return err
				})
			}()
			require.Eventually(t, func() bool { return len(s.queue) == 1 }, concurrentWait, time.Millisecond)

			release()

			require.NoError(t, <-changed)
			err := <-written
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_Store_Plan_InsideWrite(t *testing.T) {
	_, s := setupItemsStore(t)
	change := setupPut(t, 1, "items", fieldTitle, fieldNumber)
	var planned SchemaPlan
	var described Description

	setupWrite(t, s, func(*Tx) error {
		var err error
		if planned, err = s.Plan(context.Background(), change); err != nil {
			return err
		}
		described, err = s.Describe(context.Background())
		return err
	})

	assert.True(t, planned.Changes)
	assert.Equal(t, 1, described.Version)
}

func Test_Store_Change_Concurrent(t *testing.T) {
	const rounds = 20
	_, s := setupItemsStore(t)
	errs := make(chan error, 3*rounds)
	var group sync.WaitGroup
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range rounds {
				described, err := s.Describe(context.Background())
				if err == nil && len(described.Tables) != described.Version {
					err = fmt.Errorf("version %d describes %d tables", described.Version, len(described.Tables))
				}
				if err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	group.Add(1)
	go func() {
		defer group.Done()
		for range rounds {
			described, err := s.Describe(context.Background())
			if err != nil {
				errs <- err
				return
			}
			_, err = s.Plan(context.Background(), setupDrop(described.Version, "items"))
			var conflict *SchemaConflictError
			if err != nil && !errors.As(err, &conflict) {
				errs <- err
				return
			}
			err = s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create("items", Record{"title": "x"})
				return err
			})
			if err != nil {
				errs <- err
				return
			}
		}
	}()
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		setupApply(t, s, name, fieldTitle)
	}
	group.Wait()
	close(errs)

	for err := range errs {
		assert.NoError(t, err)
	}
}

func Test_Store_Change_CloseDuringChange(t *testing.T) {
	_, s := setupItemsStore(t)
	change := setupPut(t, 1, "items", fieldTitle, fieldNumber)
	release := setupBlockedWrite(t, s)

	type result struct {
		version int
		err     error
	}
	changed := make(chan result, 1)
	go func() {
		version, err := s.Change(context.Background(), change)
		changed <- result{version, err}
	}()
	require.Eventually(t, func() bool { return len(s.jobs) == 1 }, concurrentWait, time.Millisecond)
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()

	release()

	got := <-changed
	require.NoError(t, got.err)
	assert.Equal(t, 2, got.version)
	require.NoError(t, <-closed)
}
