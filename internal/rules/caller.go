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

type visitorKey struct{}

// WithVisitor returns the context of a request, which tells the visitor its places are counted for.
func WithVisitor(ctx context.Context, visitor string) context.Context {
	return context.WithValue(ctx, visitorKey{}, visitor)
}

// VisitorOf returns the visitor of the request behind ctx, "" for what no request asked, as a job.
func VisitorOf(ctx context.Context) string {
	visitor, _ := ctx.Value(visitorKey{}).(string)
	return visitor
}
