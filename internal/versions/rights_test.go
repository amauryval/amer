package versions

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

var allowedAt = []struct{ api, version string }{{"", ""}, {"", "v1"}, {"shop", ""}}

func setupAt(s *store.Store, api, version string) Access {
	return Access{API: api, Version: version, Source: s, Records: s, Writes: s, Tiles: s}
}

func runAt(t *testing.T, run func(t *testing.T, s *store.Store, access Access, fx allowFixture)) {
	t.Helper()
	for _, at := range allowedAt {
		t.Run(at.api+"/"+at.version, func(t *testing.T) {
			s := setupStore(t)
			fx := setupAllows(t, s)
			run(t, s, setupAt(s, at.api, at.version), fx)
		})
	}
}

func Test_Access_RightsAt(t *testing.T) {
	cases := []struct {
		name       string
		who        rules.Who
		table      string
		notAllowed bool
	}{
		{name: "an administrator", who: admin, table: "sealed", notAllowed: true},
		{name: "a role that writes", who: editor, table: "sealed", notAllowed: true},
		{name: "a role that only reads", who: reader, table: "sealed", notAllowed: true},
		{name: "a visitor", who: visitor, table: "sealed"},
		{name: "a user holding no role", who: stranger, table: "sealed"},
		{name: "a visitor on a table whose API is off", who: visitor, table: "hidden"},
		{name: "a user holding a role on a table whose API is off", who: editor, table: "hidden"},
	}
	for _, at := range allowedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				fx := setupAllows(t, s)
				ids := map[string]string{"sealed": fx.sealed, "hidden": fx.hidden}
				id := ids[c.table]

				_, err := setupAt(s, at.api, at.version).Apply(context.Background(), c.who,
					[]store.Write{{Op: store.Delete, Table: c.table, ID: id, Version: setupVersionOf(t, s, c.table, id)}})

				if c.notAllowed {
					var notAllowed *NotAllowedError
					require.ErrorAs(t, err, &notAllowed)
					assert.Equal(t, []string{schema.OpRead, schema.OpCreate}, notAllowed.Allows)
					return
				}
				assert.ErrorIs(t, err, store.ErrNotFound)
			})
		}
	}
}

func Test_Access_NoRead(t *testing.T) {
	runAt(t, func(t *testing.T, _ *store.Store, access Access, fx allowFixture) { assertNoRead(t, access, fx) })
}

func Test_Access_NoReadCreate(t *testing.T) {
	runAt(t, func(t *testing.T, _ *store.Store, access Access, _ allowFixture) { assertNoReadCreate(t, access) })
}

func Test_Access_NotAllowedBatch(t *testing.T) {
	runAt(t, assertNotAllowedBatch)
}
