package rules

import "context"

// Resolver tells who sends the request it was made for, and fails when that cannot be said.
type Resolver func() (Who, error)

type resolverKey struct{}

// WithResolver returns the context of a request, which tells who sends it.
func WithResolver(ctx context.Context, resolve Resolver) context.Context {
	return context.WithValue(ctx, resolverKey{}, resolve)
}

// ResolverOf returns the resolver of the request behind ctx, false when there is none.
func ResolverOf(ctx context.Context) (Resolver, bool) {
	resolve, found := ctx.Value(resolverKey{}).(Resolver)
	return resolve, found
}
