package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/gen"
)

// ParseAddress reads "GET /orders/{id}" and adds it to taken, which refuses a malformed address and
// one that neither precedes nor follows an address it holds.
func ParseAddress(taken *http.ServeMux, address string) (parsed gen.Address, err error) {
	end := strings.IndexAny(address, " \t")
	if end < 0 {
		return parsed, errors.New("a method, a space and a path are expected")
	}
	parsed = gen.Address{Method: address[:end], Path: strings.TrimLeft(address[end:], " \t")}
	if err := checkAddress(parsed); err != nil {
		return gen.Address{}, err
	}
	defer func() {
		if p := recover(); p != nil {
			parsed, err = gen.Address{}, fmt.Errorf("%v", p)
		}
	}()
	taken.Handle(parsed.Method+" "+parsed.Path, http.NotFoundHandler())
	return parsed, nil
}

func checkAddress(address gen.Address) error {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	if !slices.Contains(methods, address.Method) {
		return fmt.Errorf("the method is none of %s", strings.Join(methods, ", "))
	}
	rest, rooted := strings.CutPrefix(address.Path, "/")
	if !rooted {
		return errors.New("the path does not start with /")
	}
	first, _, _ := strings.Cut(rest, "/")
	if decoded, err := url.PathUnescape(first); err == nil {
		first = decoded
	}
	if slices.Contains([]string{"api", "_", "ws"}, first) {
		return fmt.Errorf("/%s belongs to Amer", first)
	}
	return nil
}

// served is where the function of that name answers: its own address, or else its route of the API.
func (f Function) served(name string) gen.Address {
	if f.Path != "" {
		return f.Address
	}
	return gen.Address{Method: http.MethodPost, Path: "/api/rpc/" + url.PathEscape(name)}
}

func (s *server) addresses() map[string]gen.Address {
	addresses := map[string]gen.Address{}
	for name, function := range s.functions {
		addresses[name] = function.served(name)
	}
	return addresses
}

// functionMux routes the functions having an address of their own.
func (s *server) functionMux() *http.ServeMux {
	mux := http.NewServeMux()
	for name, function := range s.functions {
		if function.Path == "" {
			continue
		}
		mux.HandleFunc(function.Method+" "+function.Path, func(w http.ResponseWriter, r *http.Request) {
			s.serveFunction(w, r, name, function.Serve)
		})
	}
	return mux
}

// addressed serves the functions having an address of their own, then the front, and fails as the
// API does.
func (s *server) addressed(mux *http.ServeMux) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		if s.front != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			s.serveFront(w, r)
			return
		}
		switch holdFailure(handler, w, r) {
		case 0:
		case http.StatusMethodNotAllowed:
			s.fail(w, r, errMethodNotAllowed)
		default:
			s.notFound(w, r)
		}
	}
}
