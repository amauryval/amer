package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/schema"
)

func setupServed(where map[string]any) *schema.Table {
	table := setupRulesSchema().Tables["items"]
	table.Public.Where = where
	return table
}

func Test_Follows(t *testing.T) {
	reader := map[string]schema.Right{"reader": schema.RightRead}
	editor := map[string]schema.Right{"editor": schema.RightWrite}
	cases := []struct {
		name      string
		table     string
		who       Who
		roles     map[string]schema.Right
		api       bool
		public    bool
		realtime  bool
		wantMay   bool
		wantWhole bool
	}{
		{name: "an absent table", table: "nope", who: Who{Administrator: true}, api: true, public: true, realtime: true},
		{name: "the administrator follows a table not served nor realtime", table: "items", who: Who{Administrator: true}, wantMay: true, wantWhole: true},
		{name: "a read right follows the table whole", table: "items", who: Who{Roles: []string{"reader"}},
			roles: reader, api: true, public: true, realtime: true, wantMay: true, wantWhole: true},
		{name: "a write right follows the table whole", table: "items", who: Who{Roles: []string{"editor"}},
			roles: editor, api: true, public: true, realtime: true, wantMay: true, wantWhole: true},
		{name: "a read right follows nothing without realtime", table: "items", who: Who{Roles: []string{"reader"}},
			roles: reader, api: true, public: true},
		{name: "a write right follows nothing without realtime", table: "items", who: Who{Roles: []string{"editor"}},
			roles: editor, api: true, public: true},
		{name: "a visitor follows the public view", table: "items", api: true, public: true, realtime: true, wantMay: true},
		{name: "a user without right follows the public view", table: "items", who: Who{Roles: []string{"viewer"}},
			roles: editor, api: true, public: true, realtime: true, wantMay: true},
		{name: "a visitor follows nothing without public", table: "items", api: true, realtime: true},
		{name: "a visitor follows nothing with api off", table: "items", public: true, realtime: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupRulesSchema()
			table := s.Tables["items"]
			table.API, table.Realtime, table.Roles = c.api, c.realtime, c.roles
			if !c.public {
				table.Public = nil
			}

			may, whole := Follows(s, c.table, c.who)

			assert.Equal(t, c.wantMay, may)
			assert.Equal(t, c.wantWhole, whole)
		})
	}
}

func Test_VisitorSees(t *testing.T) {
	titled := map[string]any{"title": "a"}
	shown := map[string]any{"title": "a"}
	draft := map[string]any{"title": "b"}
	cases := []struct {
		name     string
		where    map[string]any
		noAPI    bool
		noPublic bool
		before   map[string]any
		after    map[string]any
		want     bool
	}{
		{name: "no public", where: titled, noPublic: true, after: shown},
		{name: "api off", where: titled, noAPI: true, after: shown},
		{name: "a create of a shown record", where: titled, after: shown, want: true},
		{name: "a create of a draft", where: titled, after: draft},
		{name: "a delete of a shown record", where: titled, before: shown, want: true},
		{name: "a delete of a draft", where: titled, before: draft},
		{name: "an update entering the condition", where: titled, before: draft, after: shown, want: true},
		{name: "an update leaving the condition", where: titled, before: shown, after: draft, want: true},
		{name: "an update of a shown field", where: titled,
			before: map[string]any{"title": "a", "n": int64(1)}, after: map[string]any{"title": "a", "n": int64(2)}, want: true},
		{name: "an update of a hidden field", where: titled,
			before: map[string]any{"title": "a", "secret": "x"}, after: map[string]any{"title": "a", "secret": "y"}},
		{name: "an empty where matches everything", where: map[string]any{}, after: draft, want: true},
		{name: "a boolean condition holding true", where: map[string]any{"flag": int64(1)},
			after: map[string]any{"flag": true}, want: true},
		{name: "a boolean condition holding false", where: map[string]any{"flag": int64(1)},
			after: map[string]any{"flag": false}},
		{name: "an integer condition", where: map[string]any{"n": int64(2)}, after: map[string]any{"n": int64(2)}, want: true},
		{name: "an integer condition of another value", where: map[string]any{"n": int64(2)}, after: map[string]any{"n": int64(3)}},
		{name: "a null condition", where: map[string]any{"ref": nil}, after: map[string]any{"ref": nil}, want: true},
		{name: "a null condition of a value", where: map[string]any{"ref": nil}, after: map[string]any{"ref": "x"}},
		{name: "a list of relations whose order changes", where: titled,
			before: map[string]any{"title": "a", "tags": []string{"x", "y"}},
			after:  map[string]any{"title": "a", "tags": []string{"y", "x"}}, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			table := setupServed(c.where)
			table.API = !c.noAPI
			if c.noPublic {
				table.Public = nil
			}

			assert.Equal(t, c.want, VisitorSees(table, c.before, c.after))
		})
	}
}
