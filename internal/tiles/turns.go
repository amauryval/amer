package tiles

import (
	"context"
	"slices"
	"sync"
)

// turns shares the making slots between callers: a free one goes to who holds the fewest among those
// waiting, each in turn.
type turns struct {
	mu   sync.Mutex
	free int
	held map[string]int
	// waiting are the requests of each caller, the oldest first; order are those callers, the next
	// to be served first.
	waiting map[string][]chan struct{}
	order   []string
}

func newTurns(slots int) *turns {
	return &turns{free: slots, held: map[string]int{}, waiting: map[string][]chan struct{}{}}
}

// take waits for a slot, held until release is called.
func (t *turns) take(ctx context.Context, caller string) (release func(), _ error) {
	granted := make(chan struct{})
	t.mu.Lock()
	if len(t.waiting[caller]) == 0 {
		t.order = append(t.order, caller)
	}
	t.waiting[caller] = append(t.waiting[caller], granted)
	t.grant()
	t.mu.Unlock()
	release = func() { t.release(caller) }
	select {
	case <-granted:
		return release, nil
	case <-ctx.Done():
		t.giveUp(caller, granted)
		return nil, ctx.Err()
	}
}

// grant hands the free slots to those waiting. The caller locks.
func (t *turns) grant() {
	for t.free > 0 && len(t.order) > 0 {
		next := 0
		for i, caller := range t.order {
			if t.held[caller] < t.held[t.order[next]] {
				next = i
			}
		}
		caller := t.order[next]
		close(t.waiting[caller][0])
		t.free--
		t.held[caller]++
		t.order = slices.Delete(t.order, next, next+1)
		if t.waiting[caller] = t.waiting[caller][1:]; len(t.waiting[caller]) > 0 {
			t.order = append(t.order, caller)
		} else {
			delete(t.waiting, caller)
		}
	}
}

func (t *turns) release(caller string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.give(caller)
}

// give frees one slot of the caller. The caller locks.
func (t *turns) give(caller string) {
	t.free++
	if t.held[caller]--; t.held[caller] == 0 {
		delete(t.held, caller)
	}
	t.grant()
}

// giveUp forgets a request, or frees the slot it was granted meanwhile.
func (t *turns) giveUp(caller string, granted chan struct{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	at := slices.Index(t.waiting[caller], granted)
	if at < 0 {
		t.give(caller)
		return
	}
	if t.waiting[caller] = slices.Delete(t.waiting[caller], at, at+1); len(t.waiting[caller]) == 0 {
		delete(t.waiting, caller)
		t.order = slices.DeleteFunc(t.order, func(other string) bool { return other == caller })
	}
}
