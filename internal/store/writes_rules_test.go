package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Tx_Create_Problems(t *testing.T) {
	s := setupTreeStore(t)
	setupCreate(t, s, "items", Record{"title": "a", "code": "x"})
	err := s.Write(context.Background(), func(tx *Tx) error {
		_, err := tx.Create("items", Record{"body": 1, "code": "x", "created_at": "x", "nope": 1,
			"parent_id": testAbsent, "tags": []string{"a", "a"}, "title": "A1"})
		return err
	})
	var invalid *InvalidError
	require.ErrorAs(t, err, &invalid)
	assert.ErrorIs(t, err, ErrConstraint)
	assert.Equal(t, []schema.Problem{
		{Path: "body", Code: schema.CodeType, Params: map[string]any{"type": "text"}},
		{Path: "code", Code: schema.CodeUnique},
		{Path: "created_at", Code: schema.CodeReadOnly},
		{Path: "nope", Code: schema.CodeUnknown},
		{Path: "parent_id", Code: schema.CodeUnknownRecord, Params: map[string]any{"table": "parents"}},
		{Path: "tags", Code: schema.CodeDuplicate},
		{Path: "title", Code: schema.CodePattern, Params: map[string]any{"pattern": "[a-z]+"}},
	}, invalid.Problems)
	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM items"))
}

func Test_Tx_Create_Hooks(t *testing.T) {
	cases := []struct {
		name      string
		values    Record
		hookTitle string
		wantErr   string
	}{
		{name: "a hook completes a missing required field", values: Record{}, hookTitle: "abc"},
		{name: "a hook fixes a constraint", values: Record{"title": "A"}, hookTitle: "abc"},
		{name: "a hook breaking a constraint is refused", values: Record{"title": "abc"}, hookTitle: "A", wantErr: "title: pattern"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hook := Hook{Table: "items", Before: func(_ *Tx, change *Change) error {
				change.After["title"] = c.hookTitle
				return nil
			}}
			s := setupTreeStore(t, hook)
			var stored Record
			err := s.Write(context.Background(), func(tx *Tx) error {
				var err error
				stored, err = tx.Create("items", c.values)
				return err
			})
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.ErrorIs(t, err, ErrConstraint)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.hookTitle, stored["title"])
		})
	}
}

func Test_Tx_Create_Self(t *testing.T) {
	s := setupTreeStore(t)
	stored := setupCreate(t, s, "nodes", Record{"id": testUUIDv7, "parent_id": testUUIDv7, "links": []string{testUUIDv7}})
	assert.Equal(t, testUUIDv7, stored["parent_id"])
	assert.Equal(t, []string{testUUIDv7}, stored["links"])
}

func Test_Tx_Update_Checks(t *testing.T) {
	cases := []struct {
		name    string
		values  Record
		wantErr string
	}{
		{name: "a field given is checked", values: Record{"title": "A"}, wantErr: "title: pattern"},
		{name: "a field not given is not checked", values: Record{"body": "x"}},
		{name: "a unique field kept at its own value passes", values: Record{"code": "x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, id := setupUnruledRecord(t, Record{"title": "A", "code": "x"})
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Update("items", id, 0, c.values)
				return err
			})
			if c.wantErr == "" {
				require.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, c.wantErr)
		})
	}
}
