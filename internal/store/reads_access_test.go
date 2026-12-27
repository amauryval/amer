package store

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
)

var admin = rules.Who{Administrator: true}

func setupReads(t *testing.T) (*Store, string) {
	t.Helper()
	s := setupAccessStore(t)
	parent := setupApplied(t, s, Write{Op: Create, Table: "parents", Values: Record{"title": "p"}})[0]["id"].(string)
	item := setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "a", "parent_id": parent}})[0]["id"].(string)
	setupApplied(t, s,
		Write{Op: Create, Table: "items", Values: Record{"title": "b"}},
		Write{Op: Create, Table: "reports", Values: Record{"title": "r"}},
		Write{Op: Create, Table: "notes", Values: Record{"item_id": item}},
	)
	return s, item
}

func Test_Store_List_rights(t *testing.T) {
	cases := []struct {
		name         string
		by           rules.Who
		table        string
		wantErr      error
		wantCount    int
		wantRelation bool
	}{
		{name: "the administrator reads every field of every record", by: admin, table: "items", wantCount: 2, wantRelation: true},
		{name: "a read right reads every field of every record", by: viewer, table: "items", wantCount: 2, wantRelation: true},
		{name: "a write right reads every field of every record", by: editor, table: "items", wantCount: 2, wantRelation: true},
		{name: "the widest right of the roles wins", by: rules.Who{Roles: []string{"viewer", "editor"}}, table: "items", wantCount: 2, wantRelation: true},
		{name: "a role name is compared whatever the case", by: rules.Who{Roles: []string{"VIEWER"}}, table: "items", wantCount: 2, wantRelation: true},
		{name: "a role without right sees the public view", by: rules.Who{Roles: []string{"stranger"}}, table: "items", wantCount: 2},
		{name: "a visitor sees the public view", by: rules.Who{}, table: "items", wantCount: 2},
		{name: "a table without right is absent", by: writer, table: "parents", wantErr: ErrNotFound},
		{name: "a table the api does not serve is absent for a role", by: editor, table: "notes", wantErr: ErrNotFound},
		{name: "the administrator reads a table the api does not serve", by: admin, table: "notes", wantCount: 1},
		{name: "a read right on a table of its own", by: editor, table: "reports", wantCount: 1},
		{name: "no right on a table of its own", by: writer, table: "reports", wantErr: ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupReads(t)

			page, err := s.List(context.Background(), c.table, c.by, nil)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			require.Len(t, page.Items, c.wantCount)
			for _, record := range page.Items {
				_, has := record["parent_id"]
				assert.Equal(t, c.wantRelation, has)
			}
		})
	}
}

func Test_Store_Find_rights(t *testing.T) {
	cases := []struct {
		name         string
		by           rules.Who
		table        string
		wantErr      error
		wantRelation bool
	}{
		{name: "a read right reads every field", by: viewer, table: "items", wantRelation: true},
		{name: "a visitor reads the public view", by: rules.Who{}, table: "items"},
		{name: "a table without right is absent", by: writer, table: "parents", wantErr: ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, item := setupReads(t)

			found, err := s.Find(context.Background(), c.table, item, c.by, nil)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			_, has := found.Item["parent_id"]
			assert.Equal(t, c.wantRelation, has)
		})
	}
}

func Test_Store_List_includedByRight(t *testing.T) {
	cases := []struct {
		name    string
		by      rules.Who
		want    []string
		invalid bool
	}{
		{name: "a right on the included table receives it", by: editor, want: []string{"parents"}},
		{name: "a right on the listed table alone receives none", by: viewer},
		{name: "a visitor cannot include a field it does not see", by: rules.Who{}, invalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupReads(t)

			page, err := s.List(context.Background(), "items", c.by, url.Values{"include": {"parent_id"}})

			if c.invalid {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				return
			}
			require.NoError(t, err)
			var tables []string
			for table, records := range page.Included {
				if len(records) > 0 {
					tables = append(tables, table)
				}
			}
			assert.ElementsMatch(t, c.want, tables)
		})
	}
}
