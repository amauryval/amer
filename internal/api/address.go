package api

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/gen"
)

// ParseAddress reads "GET /orders/{id}" and adds it to taken, which refuses a malformed address and
// one that neither precedes nor follows an address it holds. One of Amer's, under base, is refused.
func ParseAddress(taken *http.ServeMux, base, address string) (parsed gen.Address, err error) {
	end := strings.IndexAny(address, " \t")
	if end < 0 {
		return parsed, errors.New("a method, a space and a path are expected")
	}
	parsed = gen.Address{Method: address[:end], Path: strings.TrimLeft(address[end:], " \t")}
	if err := checkAddress(parsed, base); err != nil {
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

func checkAddress(address gen.Address, base string) error {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	if !slices.Contains(methods, address.Method) {
		return fmt.Errorf("the method is none of %s", strings.Join(methods, ", "))
	}
	rooted := strings.HasPrefix(address.Path, "/")
	if !rooted {
		return errors.New("the path does not start with /")
	}
	if base != "" {
		return checkOutside(address.Path, base)
	}
	first := firstElement(address.Path)
	if slices.Contains([]string{"admin", "api", "ws"}, first) {
		return fmt.Errorf("/%s belongs to Amer", first)
	}
	return nil
}

// checkOutside refuses a path under the prefix. A wildcard that could cover it needs no refusal: a
// request under the prefix always goes to Amer.
func checkOutside(path, base string) error {
	decoded, err := url.PathUnescape(path)
	if err != nil {
		decoded = path
	}
	if _, under := cutBase(decoded, base); under {
		return fmt.Errorf("%s is under the prefix %s, which belongs to Amer", path, base)
	}
	return nil
}

func firstElement(path string) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	if decoded, err := url.PathUnescape(first); err == nil {
		return decoded
	}
	return first
}

// TakenNames tells, by first element of an address, the function or page of the project holding it:
// no named API takes such a name. A wildcard holds none, Amer answering first.
func TakenNames(functions map[string]Function, pages map[string]PageFunc) map[string]string {
	taken := map[string]string{}
	for _, path := range slices.Sorted(maps.Keys(pages)) {
		taken[firstElement(path)] = "the page " + path
	}
	for _, name := range slices.Sorted(maps.Keys(functions)) {
		if path := functions[name].Path; path != "" {
			taken[firstElement(path)] = "the function " + name + " at " + path
		}
	}
	delete(taken, "")
	return taken
}

// served is where the function of that name answers: its own address, or else its route of the API,
// under base.
func (f Function) served(base, name string) gen.Address {
	if f.Path != "" {
		return f.Address
	}
	return gen.Address{Method: http.MethodPost, Path: base + "/api/rpc/" + url.PathEscape(name)}
}

func (s *server) addresses() map[string]gen.Address {
	addresses := map[string]gen.Address{}
	for name, function := range s.functions {
		addresses[name] = function.served(s.base, name)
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
