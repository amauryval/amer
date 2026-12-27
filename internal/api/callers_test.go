package api

import "github.com/amauryval/amer/internal/auth"

var (
	callerVisitor     = auth.Caller{Kind: auth.Visitor}
	callerStranger    = auth.Caller{Kind: auth.SignedIn}
	callerEditor      = auth.Caller{Kind: auth.SignedIn, Roles: []string{"editor"}}
	callerAdmin       = auth.Caller{Kind: auth.SignedIn, Administrator: true, Roles: []string{"admin"}}
	callerUnavailable = auth.Caller{Kind: auth.Unavailable}
)
