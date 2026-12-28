package store

import (
	"context"
	"fmt"
	"slices"

	"github.com/amauryval/amer/internal/rules"
)

// author is who asks a write, as the hooks are told: nil when no request is behind it, and unknown
// when the request cannot say who sends it.
type author struct {
	who     *rules.Who
	unknown error
}

// authorOf asks who writes, only when a hook may be told. It may wait for the network.
func (s *Store) authorOf(ctx context.Context) author {
	if len(s.hooks) == 0 {
		return author{}
	}
	resolve, found := rules.ResolverOf(ctx)
	if !found {
		return author{}
	}
	who, err := resolve()
	if err != nil {
		return author{unknown: fmt.Errorf("the author of a write: %w", err)}
	}
	return author{who: &who}
}

func cloneCaller(who *rules.Who) *rules.Who {
	if who == nil {
		return nil
	}
	copied := *who
	copied.Roles = slices.Clone(who.Roles)
	return &copied
}
