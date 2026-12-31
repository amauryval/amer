// Package turns shares a bounded resource between callers, each held to a few places of its own.
package turns

import (
	"context"
	"slices"
	"sync"
)

// Turns shares slots between callers, each holding some at most: a free one goes to who holds the
// fewest among those waiting, each in turn. With many more slots than one may hold, none waits for
// another.
type Turns struct {
	mu   sync.Mutex
	free int
	each int
	held map[string]int
	// waiting are the requests of each caller, the oldest first; order are those callers, the next
	// to be served first.
	waiting map[string][]chan struct{}
	order   []string
}

// New shares slots, of which a caller holds each at most.
func New(slots, each int) *Turns {
	return &Turns{free: slots, each: each, held: map[string]int{}, waiting: map[string][]chan struct{}{}}
}

// Take waits for a slot, held until release is called.
func (t *Turns) Take(ctx context.Context, caller string) (release func(), _ error) {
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
func (t *Turns) grant() {
	for t.free > 0 {
		next := -1
		for i, caller := range t.order {
			if t.held[caller] < t.each && (next < 0 || t.held[caller] < t.held[t.order[next]]) {
				next = i
			}
		}
		if next < 0 {
			return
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

func (t *Turns) release(caller string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.give(caller)
}

// give frees one slot of the caller. The caller locks.
func (t *Turns) give(caller string) {
	t.free++
	if t.held[caller]--; t.held[caller] == 0 {
		delete(t.held, caller)
	}
	t.grant()
}

// giveUp forgets a request, or frees the slot it was granted meanwhile.
func (t *Turns) giveUp(caller string, granted chan struct{}) {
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

// Waiting is how many requests of a caller wait for a slot.
func (t *Turns) Waiting(caller string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.waiting[caller])
}
