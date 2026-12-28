package schema

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

var functionName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// IsFunctionName reports whether a function may take the name.
func IsFunctionName(name string) bool {
	return functionName.MatchString(name)
}

// FunctionAccess is whom a function is open to, besides the administrator.
type FunctionAccess struct {
	Public bool     `json:"public"`
	Users  bool     `json:"users"`
	Roles  []string `json:"roles"`
}

// Open reports whether the function is open to anyone else than the administrator.
func (a FunctionAccess) Open() bool {
	return a.Public || a.Users || len(a.Roles) > 0
}

// Allows reports whether a caller, signed in or not and holding the roles, may call. Names are
// compared whatever the case; the administrator is for the caller to tell.
func (a FunctionAccess) Allows(signedIn bool, roles []string) bool {
	listed := func(held string) bool {
		return slices.ContainsFunc(a.Roles, func(role string) bool { return strings.EqualFold(role, held) })
	}
	return a.Public || signedIn && (a.Users || slices.ContainsFunc(roles, listed))
}

// sorted is the access with its roles in order, nil when there is none.
func (a FunctionAccess) sorted() FunctionAccess {
	a.Roles = slices.Sorted(slices.Values(a.Roles))
	return a
}

func (a FunctionAccess) same(other FunctionAccess) bool {
	return a.Public == other.Public && a.Users == other.Users &&
		slices.Equal(a.sorted().Roles, other.sorted().Roles)
}

// encoded writes public always, and the rest only when it opens something.
func (a FunctionAccess) encoded() map[string]any {
	keys := map[string]any{"public": a.Public}
	if a.Users {
		keys["users"] = true
	}
	if len(a.Roles) > 0 {
		keys["roles"] = a.Roles
	}
	return keys
}

// decodeFunction reads what a block says of a function, nil when it withdraws.
func decodeFunction(data json.RawMessage) (*FunctionAccess, error) {
	if isNull(data) {
		return nil, nil
	}
	keys, err := object(data, "public", "users", "roles")
	if err != nil {
		return nil, err
	}
	access := &FunctionAccess{}
	for key, target := range map[string]any{"public": &access.Public, "users": &access.Users, "roles": &access.Roles} {
		if err := value(keys, key, target); err != nil {
			return nil, err
		}
	}
	c := &checker{}
	checkRoleList(c, access.Roles, "")
	return access, c.first()
}

func generateFunction(in Instance, change Change) (*Effect, []Problem, error) {
	c := &checker{}
	if !IsFunctionName(change.Function) {
		c.add("name", CodePattern, map[string]any{"pattern": functionName.String()})
	}
	checkRoleList(c, change.Access.Roles, in.AdminRole)
	if len(c.problems) > 0 {
		return nil, c.problems, nil
	}
	if in.Functions[change.Function].same(change.Access) {
		return &Effect{}, nil, nil
	}
	block, err := blockOf(map[string]any{"functions": map[string]any{
		change.Function: change.Access.sorted().encoded()}})
	return &Effect{Block: block}, nil, err
}
