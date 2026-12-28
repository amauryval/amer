package schema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Function(t *testing.T) {
	const openText = `{"functions":{"contact":{"public":true}},"tables":{}}`
	const closeText = `{"functions":{"contact":{"public":false}},"tables":{}}`
	const usersText = `{"functions":{"contact":{"public":false,"users":true}},"tables":{}}`
	const rolesText = `{"functions":{"contact":{"public":false,"roles":["a","b"]}},"tables":{}}`
	long := strings.Repeat("a", maxRoleName+1)
	cases := []struct {
		name         string
		open         map[string]FunctionAccess
		function     string
		access       FunctionAccess
		adminRole    string
		wantText     string
		wantProblems []Problem
	}{
		{name: "a function is opened", function: "contact", access: FunctionAccess{Public: true}, wantText: openText},
		{name: "a function is closed", open: map[string]FunctionAccess{"contact": {Public: true}}, function: "contact",
			wantText: closeText},
		{name: "a function is opened to the users", function: "contact", access: FunctionAccess{Users: true},
			wantText: usersText},
		{name: "a function is opened to roles, stored sorted", function: "contact",
			access: FunctionAccess{Roles: []string{"b", "a"}}, wantText: rolesText},
		{name: "an open function opened again writes nothing", open: map[string]FunctionAccess{"contact": {Public: true}},
			function: "contact", access: FunctionAccess{Public: true}},
		{name: "the same roles reordered write nothing", open: map[string]FunctionAccess{"contact": {Roles: []string{"a", "b"}}},
			function: "contact", access: FunctionAccess{Roles: []string{"b", "a"}}},
		{name: "nil roles against empty write nothing", open: map[string]FunctionAccess{"contact": {Public: true, Roles: []string{}}},
			function: "contact", access: FunctionAccess{Public: true}},
		{name: "a closed function closed again writes nothing", function: "contact"},
		{name: "a name that is not a function name is refused", function: "Contact", access: FunctionAccess{Public: true},
			wantProblems: []Problem{{Path: "name", Code: CodePattern,
				Params: map[string]any{"pattern": `^[a-z][a-z0-9_-]*$`}}}},
		{name: "a blank role is refused", function: "contact", access: FunctionAccess{Roles: []string{""}},
			wantProblems: []Problem{{Path: "roles.", Code: CodeRequired}}},
		{name: "a role named twice is refused", function: "contact", access: FunctionAccess{Roles: []string{"a", "A"}},
			wantProblems: []Problem{{Path: "roles.a", Code: CodeDuplicate}}},
		{name: "the administrator's role is refused", function: "contact", adminRole: "Admin",
			access:       FunctionAccess{Roles: []string{"admin"}},
			wantProblems: []Problem{{Path: "roles.admin", Code: CodeReadOnly}}},
		{name: "a role over the maximum is refused", function: "contact", access: FunctionAccess{Roles: []string{long}},
			wantProblems: []Problem{{Path: "roles." + long, Code: CodeMax, Params: map[string]any{"max": maxRoleName}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())
			in.Functions = c.open
			in.AdminRole = c.adminRole
			m, problems, err := Generate(in, Change{Function: c.function, Access: c.access})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Nil(t, m)
				assert.Equal(t, c.wantProblems, problems)
				return
			}
			require.NotNil(t, m)
			assert.Empty(t, problems)
			assert.Equal(t, c.wantText, textOf(t, m))
		})
	}
}
