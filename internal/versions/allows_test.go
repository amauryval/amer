package versions

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	closedDefinition = `{"fields":[{"name":"name","type":"text"}],"api":true,"roles":{"editor":"write"}}`
	hiddenDefinition = `{"fields":[{"name":"name","type":"text"}],"api":false}`
	sealedDefinition = `{"fields":[{"name":"name","type":"text"}],"api":true,"roles":{"reader":"read","editor":"write"}}`
	linkDefinition   = `{"fields":[{"name":"heading","type":"text"},{"name":"link","type":"relation","table":"closed"}],` +
		`"api":true}`
)

var (
	visitor  = rules.Who{}
	stranger = rules.Who{ID: "s"}
	editor   = rules.Who{ID: "u", Roles: []string{"editor"}}
	reader   = rules.Who{ID: "r", Roles: []string{"reader"}}
	allowed  = schema.VersionContent{On: true, Tables: []schema.VersionTable{
		{Name: "things", Table: "things", Allows: schema.Operations(), Fields: []schema.VersionField{
			{Name: "title", Field: "heading"}, {Name: "link", Field: "link"},
		}},
		{Name: "closed", Table: "closed", Allows: []string{schema.OpCreate, schema.OpUpdate, schema.OpDelete},
			Fields: []schema.VersionField{{Name: "name", Field: "name"}}},
		{Name: "hidden", Table: "hidden", Allows: schema.Operations(),
			Fields: []schema.VersionField{{Name: "name", Field: "name"}}},
		{Name: "sealed", Table: "sealed", Allows: []string{schema.OpRead, schema.OpCreate},
			Fields: []schema.VersionField{{Name: "name", Field: "name"}}},
	}}
)

type allowFixture struct {
	closed, thing, sealed, hidden string
}

func setupAllows(tb testing.TB, s *store.Store) allowFixture {
	tb.Helper()
	setupTable(tb, s, "closed", closedDefinition)
	setupTable(tb, s, "hidden", hiddenDefinition)
	setupTable(tb, s, "sealed", sealedDefinition)
	setupTable(tb, s, "things", linkDefinition)
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{Allows: map[string][]string{
		"closed": {schema.OpCreate, schema.OpUpdate, schema.OpDelete},
		"hidden": {schema.OpRead},
		"sealed": {schema.OpRead, schema.OpCreate},
	}}})
	require.Equal(tb, "v1", setupCreateVersion(tb, s))
	setupVersion(tb, s, "v1", allowed)
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{API: "shop", Create: true, Put: &allowed}})
	closed := setupCreate(tb, s, "closed", store.Record{"name": "c"})
	return allowFixture{
		closed: closed,
		thing:  setupCreate(tb, s, "things", store.Record{"heading": "t", "link": closed}),
		sealed: setupCreate(tb, s, "sealed", store.Record{"name": "s"}),
		hidden: setupCreate(tb, s, "hidden", store.Record{"name": "h"}),
	}
}

func setupCount(tb testing.TB, s *store.Store, table string) int {
	tb.Helper()
	page, err := s.List(context.Background(), table, admin, nil)
	require.NoError(tb, err)
	return len(page.Items)
}

func Test_Access_APIOff(t *testing.T) {
	cases := []struct {
		name    string
		who     rules.Who
		wantErr error
	}{
		{name: "an administrator", who: admin},
		{name: "a visitor", who: visitor, wantErr: store.ErrNotFound},
		{name: "a user holding a role", who: editor, wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			fx := setupAllows(t, s)
			access := setupAccess(s, "v1")

			_, err := access.List(context.Background(), "hidden", c.who, nil)
			assert.ErrorIs(t, err, c.wantErr)
			_, err = access.Find(context.Background(), "hidden", fx.hidden, c.who, nil)
			assert.ErrorIs(t, err, c.wantErr)
			_, err = access.Apply(context.Background(), c.who, []store.Write{{Op: store.Create, Table: "hidden",
				Values: store.Record{"name": "x"}}})
			assert.ErrorIs(t, err, c.wantErr)
		})
	}
}

func assertNoRead(t *testing.T, access Access, fx allowFixture) {

	_, err := access.List(context.Background(), "closed", admin, nil)
	assert.ErrorIs(t, err, store.ErrNotFound)
	_, err = access.Find(context.Background(), "closed", fx.closed, admin, nil)
	assert.ErrorIs(t, err, store.ErrNotFound)

	_, err = access.List(context.Background(), "things", admin, url.Values{"include": {"link"}})
	problems := setupProblemsOf(t, err)
	require.Len(t, problems, 1)
	assert.Equal(t, "include", problems[0].Path)
	assert.Equal(t, schema.CodeUnknown, problems[0].Code)

	page, err := access.List(context.Background(), "things", admin, nil)
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, fx.closed, page.Items[0]["link"])
}

func assertNoReadCreate(t *testing.T, access Access) {
	records, err := access.Apply(context.Background(), admin, []store.Write{{Op: store.Create,
		Table: "closed", Values: store.Record{"name": "x"}}})

	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.NotEmpty(t, records[0]["id"])
	assert.Equal(t, "x", records[0]["name"])
}

func assertNotAllowedBatch(t *testing.T, s *store.Store, access Access, fx allowFixture) {
	before := setupCount(t, s, "closed")

	_, err := access.Apply(context.Background(), admin, []store.Write{
		{Op: store.Create, Table: "closed", Values: store.Record{"name": "x"}},
		{Op: store.Update, Table: "sealed", ID: fx.sealed, Version: setupVersionOf(t, s, "sealed", fx.sealed),
			Values: store.Record{"name": "y"}},
	})

	var failed *store.WriteError
	require.ErrorAs(t, err, &failed)
	assert.Equal(t, 1, failed.Index)
	var notAllowed *NotAllowedError
	require.ErrorAs(t, err, &notAllowed)
	assert.Equal(t, []string{schema.OpRead, schema.OpCreate}, notAllowed.Allows)
	assert.Equal(t, before, setupCount(t, s, "closed"))
	assert.Equal(t, "s", setupStored(t, s, "sealed", fx.sealed)["name"])
}
