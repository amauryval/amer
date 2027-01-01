package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Storage keeps the settings that differ from their default, by name, each in JSON.
type Storage interface {
	ReadSettings(ctx context.Context) (map[string]string, error)
	WriteSettings(ctx context.Context, changed map[string]string, removed []string) error
}

// Keeper holds the settings of one open database.
type Keeper struct {
	storage Storage
	current atomic.Pointer[Values]

	mu      sync.Mutex // one change at a time, so that memory follows the database
	applied func(Values)
}

// Open reads the settings; one kept that cannot be read is left at its default, and said.
func Open(ctx context.Context, storage Storage, logger *slog.Logger) (*Keeper, error) {
	kept, err := storage.ReadSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the settings: %w", err)
	}
	values := Default()
	for _, name := range slices.Sorted(maps.Keys(kept)) {
		if problems := values.read(name, kept[name]); len(problems) > 0 {
			logger.Warn("A setting kept cannot be read, its default is used", "setting", name)
		}
	}
	k := &Keeper{storage: storage}
	k.current.Store(&values)
	return k, nil
}

// read sets a value as kept in the database.
func (v *Values) read(name, kept string) schema.Problems {
	var problems schema.Problems
	known, ok := byName[name]
	var given any
	decoder := json.NewDecoder(bytes.NewReader([]byte(kept)))
	decoder.UseNumber()
	if !ok || decoder.Decode(&given) != nil {
		problems.Unknown(name)
		return problems
	}
	known.set(v, given, &problems)
	return problems
}

// Current are the settings in place.
func (k *Keeper) Current() Values {
	return *k.current.Load()
}

// Watch gives applied the settings after each change, one change at a time.
func (k *Keeper) Watch(applied func(Values)) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.applied = applied
}

// Change sets the named settings and returns them all; one refused changes none.
func (k *Keeper) Change(ctx context.Context, patch map[string]any) (Values, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	values, err := k.Current().With(patch)
	if err != nil {
		return Values{}, err
	}
	if values == k.Current() {
		return values, nil
	}
	if err := k.keep(ctx, values, patch); err != nil {
		return Values{}, err
	}
	k.current.Store(&values)
	if k.applied != nil {
		k.applied(values)
	}
	return values, nil
}

// With validates and applies a patch to a copy of the settings.
func (v Values) With(patch map[string]any) (Values, error) {
	values := v
	var problems schema.Problems
	for _, name := range slices.Sorted(maps.Keys(patch)) {
		if known, ok := byName[name]; ok {
			known.set(&values, patch[name], &problems)
		} else {
			problems.Unknown(name)
		}
	}
	if len(problems) > 0 {
		return Values{}, &store.InvalidError{Problems: problems}
	}
	return values, nil
}

// keep writes the named settings, those back to their default being forgotten. It is not cut by a
// client leaving, after which the database and the memory could differ.
func (k *Keeper) keep(ctx context.Context, values Values, patch map[string]any) error {
	changed := map[string]string{}
	var removed []string
	for name := range patch {
		known := byName[name]
		value := known.get(values)
		if value == known.get(Default()) {
			removed = append(removed, name)
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("encode %s: %w", name, err)
		}
		changed[name] = string(encoded)
	}
	return k.storage.WriteSettings(context.WithoutCancel(ctx), changed, removed)
}
