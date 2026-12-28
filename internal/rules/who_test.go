package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Writes(t *testing.T) {
	cases := []struct {
		name      string
		who       Who
		notServed bool
		roles     map[string]schema.Right
		want      bool
	}{
		{name: "the administrator writes", who: Who{Administrator: true}, want: true},
		{name: "a write right writes a served table", who: Who{Roles: []string{"editor"}}, roles: map[string]schema.Right{"editor": schema.RightWrite}, want: true},
		{name: "a read right does not write", who: Who{Roles: []string{"editor"}}, roles: map[string]schema.Right{"editor": schema.RightRead}},
		{name: "a role without right does not write", who: Who{Roles: []string{"viewer"}}, roles: map[string]schema.Right{"editor": schema.RightWrite}},
		{name: "a write right does not write a table not served", who: Who{Roles: []string{"editor"}}, notServed: true, roles: map[string]schema.Right{"editor": schema.RightWrite}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupRulesSchema()
			s.Tables["items"].API = !c.notServed
			s.Tables["items"].Roles = c.roles

			assert.Equal(t, c.want, Writes(c.who, s.Tables["items"]))
		})
	}
}
