package amer

import (
	"errors"
	"net/http"

	"github.com/amauryval/amer/internal/rules"
)

// CallerOf tells who sends a request the instance serves; a function returns its error as is, to
// answer unavailable. Ask before answering: a session renewed meanwhile is written in the headers.
func CallerOf(r *http.Request) (Caller, error) {
	resolve, found := rules.ResolverOf(r.Context())
	if !found {
		return Caller{}, errors.New("amer: the request is not one an instance serves")
	}
	return resolve()
}
