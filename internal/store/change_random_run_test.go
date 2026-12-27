package store

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	randomSeeds = 40
	randomSteps = 14
)

var errRollBack = errors.New("roll back")

func Test_Store_Change_Random(t *testing.T) {
	for seed := range randomSeeds {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			runRandomChanges(t, rand.New(rand.NewSource(int64(seed))))
		})
	}
}

func runRandomChanges(t *testing.T, r *rand.Rand) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	ids := setupRandomTables(t, s)
	cur := schema.Definition{Fields: []schema.FieldDefinition{}}
	version := setupChanged(t, s, SchemaChange{Version: setupVersion(t, s), Change: schema.Change{Table: "items", Put: &cur}})

	for range randomSteps {
		setupRandomRecords(t, s, r, cur, ids)
		next, nextVersion, changed := changeRandomly(t, s, version, cur, mutateRandom(r, cur))
		if changed {
			cur, version = next, nextVersion
		}
	}
	checkReopen(t, s, opts)
}

func setupRandomTables(t *testing.T, s *Store) []string {
	t.Helper()
	var ids []string
	for _, name := range []string{"a", "b"} {
		setupApply(t, s, name, fieldTitle)
		for i := range 2 {
			id := setupCreatedID(t, s, name, Record{"title": fmt.Sprint(i)})
			if name == "a" {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func setupRandomRecords(t *testing.T, s *Store, r *rand.Rand, cur schema.Definition, ids []string) {
	t.Helper()
	for range 2 {
		record := Record{}
		for _, f := range cur.Fields {
			if r.Intn(4) > 0 {
				record[f.Name] = randomValue(r, f.Type, randomPool(t, s, f.Table, ids))
			}
		}
		err := s.Write(context.Background(), func(tx *Tx) error {
			_, err := tx.Create("items", record)
			return err
		})
		var invalid *InvalidError
		if err != nil && !errors.As(err, &invalid) && !errors.Is(err, ErrConstraint) {
			t.Fatalf("write: %v", err)
		}
	}
}

func randomPool(t *testing.T, s *Store, table string, ids []string) []string {
	t.Helper()
	if table != "b" {
		return ids
	}
	pool, err := readStrings(context.Background(), s.readers, "SELECT id FROM b")
	require.NoError(t, err)
	return pool
}

// changeRandomly makes one change and checks what it did; a refused change leaves the schema as it was.
func changeRandomly(t *testing.T, s *Store, version int, cur, want schema.Definition) (schema.Definition, int, bool) {
	t.Helper()
	ctx := context.Background()
	before := rowsOf(t, s)
	change := SchemaChange{Version: version, Change: schema.Change{Table: "items", Put: &want}}
	plan, planErr := s.Plan(ctx, change)
	next, err := s.Change(ctx, change)
	if err != nil {
		var invalid *InvalidError
		var byHand *schema.ByHandError
		if !errors.As(err, &invalid) && !errors.As(err, &byHand) {
			t.Fatalf("unexpected error: %v\nsql %s", err, plan.SQL)
		}
		assert.Equal(t, before, rowsOf(t, s), "records changed by a refused change")
		return cur, version, false
	}
	require.NoError(t, planErr)
	assert.Empty(t, plan.Problems)

	after := rowsOf(t, s)
	assert.Len(t, after, len(before))
	checkKept(t, cur, want, before, after, plan.Lost)
	got := setupDescribed(t, s).Tables["items"].Definition
	assert.True(t, sameDefinition(normalDefinition(got), normalDefinition(want)), "described %s", jsonOf(got))
	checkRecordsValid(t, s, want, after)
	again, err := s.Plan(ctx, SchemaChange{Version: next, Change: schema.Change{Table: "items", Put: &got}})
	require.NoError(t, err)
	assert.Empty(t, again.SQL, "an identical definition writes")
	return got, next, true
}

func rowsOf(t *testing.T, s *Store) map[string]Record {
	t.Helper()
	ctx := context.Background()
	ids, err := readStrings(ctx, s.readers, "SELECT id FROM items")
	require.NoError(t, err)
	rows := map[string]Record{}
	err = s.Write(ctx, func(tx *Tx) error {
		for _, id := range ids {
			record, err := tx.Get("items", id)
			if err != nil {
				return err
			}
			rows[id] = record
		}
		return nil
	})
	require.NoError(t, err)
	return rows
}

// checkKept checks that the system columns and the values of each kept field are as the change announced.
func checkKept(t *testing.T, cur, want schema.Definition, before, after map[string]Record, lost map[string]int) {
	t.Helper()
	old := map[string]schema.FieldDefinition{}
	for _, f := range cur.Fields {
		old[f.Name] = f
	}
	renamed := map[string]bool{}
	for _, f := range want.Fields {
		if f.Was != "" {
			renamed[f.Was] = true
		}
	}
	for _, f := range want.Fields {
		source := f.Was
		if source == "" && !renamed[f.Name] {
			source = f.Name
		}
		previous, existed := old[source]
		if !existed {
			continue
		}
		gone := 0
		for id, b := range before {
			a := after[id]
			for _, column := range []string{columnVersion, columnCreatedAt, columnUpdatedAt} {
				assert.Equal(t, b[column], a[column], column)
			}
			if previous.Type == f.Type && previous.Table == f.Table {
				assert.Equal(t, b[source], a[f.Name], f.Name)
				continue
			}
			if lostValue(f, b[source], a[f.Name]) {
				gone++
			}
		}
		if previous.Type != f.Type || previous.Table != f.Table {
			assert.Equal(t, gone, lost[f.Name], "values lost by %s", f.Name)
		}
	}
}

func lostValue(f schema.FieldDefinition, before, after any) bool {
	list, isList := before.([]string)
	if f.Type == schema.Relations && isList {
		kept, _ := after.([]string)
		return len(list) != len(kept)
	}
	lost := !emptyValue(before) && emptyValue(after)
	if isList && f.Type == schema.Relation && len(list) > 1 {
		lost = true
	}
	return lost
}

func checkRecordsValid(t *testing.T, s *Store, want schema.Definition, after map[string]Record) {
	t.Helper()
	for id, record := range after {
		values := Record{}
		for _, f := range want.Fields {
			values[f.Name] = record[f.Name]
		}
		err := s.Write(context.Background(), func(tx *Tx) error {
			if _, err := tx.Update("items", id, record[columnVersion].(int64), values); err != nil {
				return err
			}
			return errRollBack
		})
		assert.ErrorIs(t, err, errRollBack, "record %s refused after the change", id)
	}
}

// checkReopen checks that a restart and a replay of the migrations give the tables as they are.
func checkReopen(t *testing.T, s *Store, opts Options) {
	t.Helper()
	last := setupDescribed(t, s)
	require.NoError(t, s.Close())

	for _, again := range []*Store{setupStore(t, opts), setupStore(t, setupReplayOptions(t, opts))} {
		described := setupDescribed(t, again)
		for name := range last.Tables {
			assert.Equal(t, jsonOf(last.Tables[name].Definition), jsonOf(described.Tables[name].Definition), name)
		}
	}
}
