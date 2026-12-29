package archives

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"time"
)

const (
	listKept  = time.Minute
	listBound = 4 * time.Second
	// labelLimit bounds what is read of a pin.
	labelLimit = 4 << 10
)

// copies is what the storage holds: the size of each archive and the label of each pin.
type copies struct {
	sizes  map[string]int64
	labels map[string]string
}

func (c copies) pinned() map[string]bool {
	pinned := make(map[string]bool, len(c.labels))
	for name := range c.labels {
		pinned[name] = true
	}
	return pinned
}

// remoteList keeps what the storage answered, its failure included.
type remoteList struct {
	mu   sync.Mutex
	at   time.Time
	held copies
	err  error
}

// forget makes the next listing ask the storage again.
func (a *Archives) forget() {
	a.remote.mu.Lock()
	defer a.remote.mu.Unlock()
	a.remote.at = time.Time{}
}

// recentCopies is what the storage held a minute ago at most, asked for a few seconds at most.
func (a *Archives) recentCopies(ctx context.Context) (copies, error) {
	a.remote.mu.Lock()
	defer a.remote.mu.Unlock()
	if !a.remote.at.IsZero() && time.Since(a.remote.at) < listKept {
		return a.remote.held, a.remote.err
	}
	bounded, cancel := context.WithTimeout(ctx, listBound)
	defer cancel()
	held, err := a.listCopies(bounded)
	// A caller gone says nothing of the storage.
	if ctx.Err() != nil {
		return held, err
	}
	if err != nil {
		a.logger.Warn("The storage of the archives cannot be read", "error", err)
	}
	a.remote.at, a.remote.held, a.remote.err = time.Now(), held, err
	return held, err
}

func (a *Archives) listCopies(ctx context.Context) (copies, error) {
	held := copies{sizes: map[string]int64{}, labels: map[string]string{}}
	objects, err := a.bucket.List(ctx)
	if err != nil {
		return held, fmt.Errorf("list the storage: %w", err)
	}
	var pins []string
	for _, object := range objects {
		if name, ok := strings.CutSuffix(object.Name, sealedSuffix); ok && isName(name) {
			held.sizes[name] = object.Size
		}
		if name, ok := strings.CutSuffix(object.Name, pinSuffix); ok && isName(name) {
			pins = append(pins, name)
		}
	}
	for _, name := range pins {
		label, err := a.remoteLabel(ctx, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return held, err
		}
		held.labels[name] = label
	}
	return held, nil
}

func (a *Archives) remoteLabel(ctx context.Context, name string) (label string, err error) {
	content, err := a.bucket.Get(ctx, name+pinSuffix)
	if err != nil {
		return "", fmt.Errorf("read the pin of %s: %w", name, err)
	}
	defer func() { err = errors.Join(err, content.Close()) }()
	read, err := io.ReadAll(io.LimitReader(content, labelLimit))
	if err != nil {
		return "", fmt.Errorf("read the pin of %s: %w", name, err)
	}
	return string(read), nil
}

func isName(text string) bool {
	_, ok := ParseName(text)
	return ok
}
