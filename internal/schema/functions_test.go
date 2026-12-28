package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_FunctionAccess_Allows(t *testing.T) {
	cases := []struct {
		name     string
		access   FunctionAccess
		signedIn bool
		roles    []string
		want     bool
	}{
		{name: "nothing opened is closed to a visitor", access: FunctionAccess{}},
		{name: "nothing opened is closed to a user", access: FunctionAccess{}, signedIn: true, roles: []string{"editor"}},
		{name: "public is open to a visitor", access: FunctionAccess{Public: true}, want: true},
		{name: "public is open to a user", access: FunctionAccess{Public: true}, signedIn: true, want: true},
		{name: "users is closed to a visitor", access: FunctionAccess{Users: true}},
		{name: "users is open to a user without a role", access: FunctionAccess{Users: true}, signedIn: true, want: true},
		{name: "roles is closed to a visitor holding it", access: FunctionAccess{Roles: []string{"Editor"}}, roles: []string{"editor"}},
		{name: "roles is closed to a user with another role", access: FunctionAccess{Roles: []string{"Editor"}}, signedIn: true, roles: []string{"viewer"}},
		{name: "roles is closed to a user without roles", access: FunctionAccess{Roles: []string{"Editor"}}, signedIn: true},
		{name: "roles is open to a user holding it", access: FunctionAccess{Roles: []string{"Editor"}}, signedIn: true, roles: []string{"viewer", "editor"}, want: true},
		{name: "roles is open whatever the case", access: FunctionAccess{Roles: []string{"editor"}}, signedIn: true, roles: []string{"EDITOR"}, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, c.access.Allows(c.signedIn, c.roles))
		})
	}
}
