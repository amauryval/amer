package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"runtime/debug"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const maxWriteDepth = 16

// Hook is called around the writes of one table. Before runs inside the transaction and may
// complete Change.After, write through the Tx or refuse; After runs once committed.
type Hook struct {
	Table  string
	Before func(*Tx, *Change) error
	After  func(context.Context, Change) error
}

func groupHooks(hooks []Hook, tables map[string]*table) (map[string][]Hook, error) {
	grouped := map[string][]Hook{}
	for _, hook := range hooks {
		if _, ok := tables[hook.Table]; !ok {
			return nil, fmt.Errorf("hook: %w: %q", ErrUnknownTable, hook.Table)
		}
		grouped[hook.Table] = append(grouped[hook.Table], hook)
	}
	return grouped, nil
}

// write runs one write of a table, all of it or nothing when it may take several steps.
func (t *Tx) write(name string, fn func(*table) error) error {
	tbl, err := t.table(name)
	if err != nil {
		return err
	}
	if t.depth >= maxWriteDepth {
		return fmt.Errorf("write to %q: hooks write more than %d levels deep", name, maxWriteDepth)
	}
	t.depth++
	defer func() { t.depth-- }()
	if !tbl.composite() && !slices.ContainsFunc(t.store.hooks[name], func(h Hook) bool { return h.Before != nil }) {
		return fn(tbl)
	}
	return t.atomically(func() error { return fn(tbl) })
}

func (t *Tx) atomically(fn func() error) (err error) {
	if _, err := t.exec("SAVEPOINT hooked"); err != nil {
		return t.fail(err)
	}
	mark, touched, succeeded := len(t.changes), maps.Clone(t.touched), false
	defer func() {
		statements := []string{"RELEASE hooked"}
		if !succeeded {
			t.changes, t.touched = t.changes[:mark], touched
			statements = []string{"ROLLBACK TO hooked", "RELEASE hooked"}
		}
		for _, statement := range statements {
			if _, execErr := t.exec(statement); execErr != nil {
				err = errors.Join(err, t.fail(execErr))
				return
			}
		}
	}()
	err = fn()
	succeeded = err == nil
	return err
}

// fail marks the transaction as unable to keep its promises: the whole group fails.
func (t *Tx) fail(err error) error {
	t.broken = fmt.Errorf("savepoint: %w", err)
	return t.broken
}

func (t *Tx) before(tbl *table, change *Change) error {
	hooks := t.store.hooks[tbl.name]
	if len(hooks) > 0 && t.author.unknown != nil {
		return t.author.unknown
	}
	expected := change.After.clone()
	for _, hook := range hooks {
		if hook.Before == nil {
			continue
		}
		change.Before = change.Before.clone()
		change.Author = cloneCaller(t.author.who)
		if err := hook.Before(t, change); err != nil {
			return err
		}
	}
	if change.Op == Delete {
		return nil
	}
	return completeAfter(change, expected)
}

// completeAfter checks what the hooks left in Change.After, where no system column may change.
func completeAfter(change *Change, expected Record) error {
	for _, name := range schema.SystemColumns {
		value, set := change.After[name]
		original, was := expected[name]
		if set != was || !rules.SameValue(value, original) {
			return fmt.Errorf("column %q is set by the engine, not by a hook", name)
		}
	}
	return nil
}

func (s *Store) runAfter(ctx context.Context, changes []Change) {
	for _, change := range changes {
		for _, hook := range s.hooks[change.Table] {
			if hook.After != nil {
				s.callAfter(ctx, hook, change.clone())
			}
		}
	}
}

func (s *Store) callAfter(ctx context.Context, hook Hook, change Change) {
	defer func() {
		if p := recover(); p != nil {
			s.logger.Error("after hook panicked", "table", change.Table, "op", change.Op,
				"panic", p, "stack", string(debug.Stack()))
		}
	}()
	if err := hook.After(ctx, change); err != nil {
		s.logger.Error("after hook failed", "table", change.Table, "op", change.Op, "error", err)
	}
}
