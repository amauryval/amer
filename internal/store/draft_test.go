package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDraft(tb testing.TB, s *Store, fields ...string) *Draft {
	tb.Helper()
	draft, err := s.Draft(context.Background(), setupPut(tb, setupVersion(tb, s), "items", fields...))
	require.NoError(tb, err)
	return draft
}

func Test_Store_Draft_Refused(t *testing.T) {
	unique := []schema.Problem{{Path: "name", Code: schema.CodeUnique}}
	cases := []struct {
		name         string
		stale        bool
		table        string
		wantProblems []schema.Problem
	}{
		{name: "a stale version is refused", stale: true, table: "lib_items"},
		{name: "a name taken is refused", table: "items", wantProblems: unique},
		{name: "a name taken in another case is refused", table: "ITEMS", wantProblems: unique},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", fieldTitle)
			change := setupPut(t, setupVersion(t, s), c.table, fieldTitle)
			if c.stale {
				change.Version = 0
			}

			_, err := s.Draft(context.Background(), change)

			if c.stale {
				var conflict *SchemaConflictError
				require.ErrorAs(t, err, &conflict)
				assert.Equal(t, 1, conflict.Current)
				return
			}
			var invalid *InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, c.wantProblems, invalid.Problems)
		})
	}
}

func Test_Store_Draft_InvalidAsChange(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	change := setupPutJSON(t, setupVersion(t, s), "lib_items", `{"fields":[{"name":"Bad","type":"text"}]}`)

	_, err := s.Draft(context.Background(), change)

	var draftInvalid *InvalidError
	require.ErrorAs(t, err, &draftInvalid)
	_, err = s.Change(context.Background(), change)
	var changeInvalid *InvalidError
	require.ErrorAs(t, err, &changeInvalid)
	assert.Equal(t, changeInvalid.Problems, draftInvalid.Problems)
}

func Test_Store_Draft_WritesNothing(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	version := setupVersion(t, s)

	setupDraft(t, s, fieldTitle)

	assert.Equal(t, version, setupVersion(t, s))
	assert.NotContains(t, setupDescribed(t, s).Tables, "items")
}

func Test_Draft_Check(t *testing.T) {
	cases := []struct {
		name        string
		fields      []string
		values      Record
		want        Record
		wantInvalid bool
	}{
		{name: "the values of a valid record are stored", fields: []string{fieldTitle},
			values: Record{"title": "a"}, want: Record{"title": "a"}},
		{name: "a required field left out", fields: []string{`{"name":"title","type":"text","required":true}`},
			values: Record{}, wantInvalid: true},
		{name: "a text given a number", fields: []string{fieldTitle}, values: Record{"title": 3}, wantInvalid: true},
		{name: "an integer beyond int64", fields: []string{fieldNumber},
			values: Record{"n": json.Number("9223372036854775808")}, wantInvalid: true},
		{name: "a line on a point field", fields: []string{setupGeometry("a", "point", 4326)},
			values: Record{"a": json.RawMessage(geometryLine)}, wantInvalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			draft := setupDraft(t, s, c.fields...)
			setupApply(t, s, "items", c.fields...)

			record, problems := draft.Check(c.values)

			var want []schema.Problem
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create("items", c.values)
				return err
			})
			if err != nil {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				want = invalid.Problems
			}
			assert.ElementsMatch(t, want, problems)
			assert.Equal(t, c.wantInvalid, len(problems) > 0)
			if !c.wantInvalid {
				assert.Equal(t, c.want, record)
			}
		})
	}
}
