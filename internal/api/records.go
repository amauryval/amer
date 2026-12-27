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

// Records reads the records of the tables, as the administrator or as a visitor.
type Records interface {
	List(ctx context.Context, table string, admin bool, params url.Values) (store.Page, error)
	Find(ctx context.Context, table, id string, admin bool, params url.Values) (store.Item, error)
}

// The routes of the tables are described by the OpenAPI the instance makes (ADR-0022), not by swag.
func (s *server) listRecords(w http.ResponseWriter, r *http.Request) {
	s.answerRead(w, r, func(admin bool, params url.Values) (any, error) {
		return s.records.List(r.Context(), r.PathValue("table"), admin, params)
	})
}

func (s *server) findRecord(w http.ResponseWriter, r *http.Request) {
	s.answerRead(w, r, func(admin bool, params url.Values) (any, error) {
		return s.records.Find(r.Context(), r.PathValue("table"), r.PathValue("id"), admin, params)
	})
}

func (s *server) answerRead(w http.ResponseWriter, r *http.Request, read func(bool, url.Values) (any, error)) {
	params, err := queryParams(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	admin, err := s.readsAsAdmin(w, r, params[rules.ParamAs])
	if err != nil {
		s.fail(w, r, err)
		return
	}
	answer, err := read(admin, params)
	if err != nil {
		s.fail(w, r, err)
		return
	}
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

// readsAsAdmin tells whose answer the caller receives; as=admin is refused to anyone else.
func (s *server) readsAsAdmin(w http.ResponseWriter, r *http.Request, as []string) (bool, error) {
	refused := refusalOf(s.signIn.Caller(w, r))
	switch {
	case refused == nil:
		return !slices.Contains(as, rules.AsVisitor), nil
	case errors.Is(refused, errSignInUnavailable), slices.Contains(as, rules.AsAdmin):
		return false, refused
	default:
		return false, nil
	}
}
