package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Store_ChangeAPI(t *testing.T) {
	replaced := []schema.VersionTable{{Name: "items", Table: "items", Allows: []string{schema.OpRead},
		Fields: []schema.VersionField{{Name: "title", Field: "title"}}}}
	put := func(api, name string) func(tb testing.TB, version int) SchemaChange {
		return func(tb testing.TB, version int) SchemaChange {
			return setupAPIChange(version, schema.VersionChange{API: api, Name: name,
				Put: &schema.VersionContent{Tables: replaced}})
		}
	}
	shop := func(tb testing.TB, s *Store) {
		setupCreateAPI(tb, s, "shop")
	}
	cases := []struct {
		name       string
		steps      func(tb testing.TB, s *Store)
		change     func(tb testing.TB, version int) SchemaChange
		wantErr    bool
		wantServed []string
		wantTables []schema.VersionTable
	}{
		{name: "the current one of a named API replaced", steps: shop, change: put("shop", ""), wantTables: replaced},
		{name: "the current one of the main API refused", change: put("", ""), wantErr: true},
		{name: "the current one of a named API by its number refused", steps: shop, change: put("shop", "v1"), wantErr: true},
		{name: "an unknown API refused", change: put("nope", ""), wantErr: true},
		{name: "the main API dropped refused", change: func(tb testing.TB, version int) SchemaChange {
			return setupAPIChange(version, schema.VersionChange{Drop: true})
		}, wantErr: true},
		{name: "a table a named API serves dropped refused", steps: shop, change: func(tb testing.TB, version int) SchemaChange {
			return setupDrop(version, "items")
		}, wantServed: []string{"shop/v1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}

			_, err := s.Change(context.Background(), c.change(t, setupVersion(t, s)))

			switch {
			case c.wantErr:
				assert.ErrorIs(t, err, ErrNotFound)
			case c.wantServed != nil:
				var served *schema.ServedError
				require.ErrorAs(t, err, &served)
				assert.Equal(t, c.wantServed, served.Versions)
			default:
				require.NoError(t, err)
				assert.Equal(t, c.wantTables, setupAPIRecord(t, s, "shop").Tables)
			}
		})
	}
}
