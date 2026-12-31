package turns

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const awaitFor = 5 * time.Second

func setupTimed(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), awaitFor)
	t.Cleanup(cancel)
	return ctx
}

type asking struct {
	granted chan func()
	failed  chan error
	cancel  context.CancelFunc
}

func setupAsking(t *testing.T, take func(context.Context, string) (func(), error), caller string) *asking {
	t.Helper()
	ctx, cancel := context.WithCancel(setupTimed(t))
	a := &asking{granted: make(chan func(), 1), failed: make(chan error, 1), cancel: cancel}
	go func() {
		release, err := take(ctx, caller)
		if err != nil {
			a.failed <- err
			return
		}
		a.granted <- release
	}()
	return a
}

func (a *asking) await(t *testing.T) func() {
	t.Helper()
	select {
	case release := <-a.granted:
		return release
	case err := <-a.failed:
		t.Fatalf("the slot was refused: %v", err)
	case <-time.After(awaitFor):
		t.Fatal("the slot was never granted")
	}
	return nil
}

func (a *asking) refusal(t *testing.T) error {
	t.Helper()
	select {
	case err := <-a.failed:
		return err
	case <-time.After(awaitFor):
		t.Fatal("the request never ended")
	}
	return nil
}

func awaitQueued(t *testing.T, tn *Turns, caller string, n int) {
	t.Helper()
	deadline := time.Now().Add(awaitFor)
	for {
		queued := tn.Waiting(caller)
		if queued == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d requests of %s are queued, want %d", queued, caller, n)
		}
		time.Sleep(time.Millisecond)
	}
}

func Test_Turns_Take(t *testing.T) {
	t.Run("a lone caller takes every free slot", func(t *testing.T) {
		tn := New(3, 3)
		for range 3 {
			_, err := tn.Take(setupTimed(t), "a")
			require.NoError(t, err)
		}
		assert.Equal(t, 0, tn.free)
		assert.Equal(t, 3, tn.held["a"])
		short, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		defer cancel()
		_, err := tn.Take(short, "a")
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
	t.Run("a freed slot goes to the caller holding fewest", func(t *testing.T) {
		tn := New(2, 2)
		held, err := tn.Take(setupTimed(t), "a")
		require.NoError(t, err)
		_, err = tn.Take(setupTimed(t), "a")
		require.NoError(t, err)
		setupAsking(t, tn.Take, "a")
		awaitQueued(t, tn, "a", 1)
		other := setupAsking(t, tn.Take, "b")
		awaitQueued(t, tn, "b", 1)
		held()
		other.await(t)
		assert.Equal(t, 1, tn.held["a"])
		assert.Equal(t, 1, tn.held["b"])
	})
	t.Run("a caller takes its turn behind the others waiting", func(t *testing.T) {
		tn := New(1, 1)
		held, err := tn.Take(setupTimed(t), "a")
		require.NoError(t, err)
		first := setupAsking(t, tn.Take, "a")
		awaitQueued(t, tn, "a", 1)
		other := setupAsking(t, tn.Take, "b")
		awaitQueued(t, tn, "b", 1)
		again := setupAsking(t, tn.Take, "a")
		awaitQueued(t, tn, "a", 2)
		held()
		first.await(t)()
		assert.Equal(t, 1, tn.held["b"])
		other.await(t)()
		again.await(t)
	})
}

func Test_Turns_Each(t *testing.T) {
	tn := New(3, 1)
	held, err := tn.Take(setupTimed(t), "a")
	require.NoError(t, err)
	again := setupAsking(t, tn.Take, "a")
	awaitQueued(t, tn, "a", 1)
	_, err = tn.Take(setupTimed(t), "b")
	require.NoError(t, err, "another caller waits for nobody")
	assert.Equal(t, 1, tn.held["a"])
	held()
	again.await(t)
}

func Test_Turns_GiveUp(t *testing.T) {
	t.Run("a request given up leaves nothing waiting", func(t *testing.T) {
		tn := New(1, 1)
		held, err := tn.Take(setupTimed(t), "a")
		require.NoError(t, err)
		gone := setupAsking(t, tn.Take, "b")
		awaitQueued(t, tn, "b", 1)
		gone.cancel()
		require.ErrorIs(t, gone.refusal(t), context.Canceled)
		assert.Empty(t, tn.waiting)
		assert.Empty(t, tn.order)
		held()
		assert.Equal(t, 1, tn.free)
		assert.Empty(t, tn.held)
	})
	t.Run("a request granted and then given up frees its slot", func(t *testing.T) {
		tn := New(1, 1)
		held, err := tn.Take(setupTimed(t), "a")
		require.NoError(t, err)
		granted := make(chan struct{})
		tn.waiting["b"] = []chan struct{}{granted}
		tn.order = []string{"b"}
		held()
		tn.giveUp("b", granted)
		assert.Equal(t, 1, tn.free)
		assert.Empty(t, tn.held)
		assert.Empty(t, tn.waiting)
		assert.Empty(t, tn.order)
	})
}
