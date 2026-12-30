package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Records reads the records of the tables, as who asks may read them.
type Records interface {
	List(ctx context.Context, table string, who rules.Who, params url.Values) (store.Page, error)
	Find(ctx context.Context, table, id string, who rules.Who, params url.Values) (store.Item, error)
}

// The routes of the tables are described by the OpenAPI the instance makes (ADR-0022), not by swag.
func (s *server) listRecords(w http.ResponseWriter, r *http.Request) {
	s.answerRead(w, r, func(who rules.Who, params url.Values) (any, error) {
		return s.recordsOf(r, params[rules.ParamAs]).List(r.Context(), r.PathValue("table"), who, params)
	})
}

func (s *server) findRecord(w http.ResponseWriter, r *http.Request) {
	s.answerRead(w, r, func(who rules.Who, params url.Values) (any, error) {
		return s.recordsOf(r, params[rules.ParamAs]).Find(r.Context(), r.PathValue("table"), r.PathValue("id"), who, params)
	})
}

func (s *server) answerRead(w http.ResponseWriter, r *http.Request, read func(rules.Who, url.Values) (any, error)) {
	params, err := queryParams(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	who, err := readsAs(r, params[rules.ParamAs])
	if err != nil {
		s.fail(w, r, err)
		return
	}
	answer, err := read(who, params)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.project(r, who, answer); err != nil {
		s.fail(w, r, err)
		return
	}
	s.addressIncluded(answer)
	s.writeJSON(w, r, http.StatusOK, answer)
}

// queryParams refuses a query it cannot read whole, so that no filter is silently dropped.
func queryParams(r *http.Request) (url.Values, error) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, errors.Join(err, &store.InvalidError{
			Problems: []schema.Problem{{Path: "query", Code: schema.CodeUnknown}},
		})
	}
	return params, nil
}

// readsAs tells whose answer the caller receives. as=visitor asks the provider nothing; as=user is
// refused to who is signed out, and as=admin to anyone but the administrator.
func readsAs(r *http.Request, as []string) (rules.Who, error) {
	asAdmin, asUser := slices.Contains(as, rules.AsAdmin), slices.Contains(as, rules.AsUser)
	if !asAdmin && !asUser && slices.Contains(as, rules.AsVisitor) {
		return rules.Who{}, nil
	}
	caller, err := identify(r)
	switch {
	case err != nil:
	case asAdmin:
		err = refusal(caller, AccessAdmin)
	case asUser:
		err = refusal(caller, AccessRules)
	}
	return rightsOf(caller), err
}
