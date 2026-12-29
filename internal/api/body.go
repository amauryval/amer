package api

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	paramVersion = "_version"
	paramDryRun  = "dry_run"
)

// problems gathers all that is wrong with a write before it reaches the store.
type problems struct {
	schema.Problems
}

func (p *problems) wrongType(path, wanted string) {
	p.Add(path, schema.CodeType, map[string]any{"type": wanted})
}

func (p problems) err() error {
	if len(p.Problems) == 0 {
		return nil
	}
	return &store.InvalidError{Problems: p.Problems}
}

// wholeNumber reads a whole number, floor at least, such as the version a change was made from.
func (p *problems) wholeNumber(path string, given any, present bool, floor int64) int64 {
	if !present {
		p.Add(path, schema.CodeRequired, nil)
		return 0
	}
	text, isNumber := given.(json.Number)
	// Out of range, the number parsed is the furthest one of its sign.
	number, err := strconv.ParseInt(string(text), 10, 64)
	switch {
	case !isNumber || err != nil && !errors.Is(err, strconv.ErrRange):
		p.wrongType(path, string(schema.Integer))
	case number < floor:
		p.Add(path, schema.CodeMin, map[string]any{keyMin: floor})
	}
	return number
}

// unknownParams refuses every parameter of the query but those named.
func (p *problems) unknownParams(params map[string][]string, named ...string) {
	for _, name := range slices.Sorted(maps.Keys(params)) {
		if !slices.Contains(named, name) {
			p.Unknown(name)
		}
	}
}

// query reads the query of a route taking the parameters named, noting every other.
func (p *problems) query(r *http.Request, named ...string) (url.Values, error) {
	params, err := queryParams(r)
	if err == nil {
		p.unknownParams(params, named...)
	}
	return params, err
}

// single reads a parameter, given once at most.
func (p *problems) single(params url.Values, name string) (string, bool) {
	given, present := params[name]
	if len(given) > 1 {
		p.Add(name, schema.CodeDuplicate, nil)
	}
	if !present {
		return "", false
	}
	return given[0], true
}

func (p *problems) versionParam(params url.Values, name string, floor int64) int64 {
	text, present := p.single(params, name)
	return p.wholeNumber(name, json.Number(text), present, floor)
}

// boolParam reads a parameter that is true or false, false when absent.
func (p *problems) boolParam(params map[string][]string, name string) bool {
	text, present := p.single(params, name)
	if present && text != strconv.FormatBool(true) && text != strconv.FormatBool(false) {
		p.wrongType(name, "boolean")
	}
	return text == strconv.FormatBool(true)
}

// writtenBody reads the body of a write, a JSON object alone, on a route taking no parameter.
func writtenBody(r *http.Request) (map[string]any, error) {
	var p problems
	if _, err := p.query(r); err != nil {
		return nil, err
	}
	if err := p.err(); err != nil {
		return nil, err
	}
	return readObject(r.Body)
}

// queryVersion reads the version of a delete, its only parameter.
func queryVersion(r *http.Request) (int64, error) {
	var p problems
	params, err := p.query(r, paramVersion)
	if err != nil {
		return 0, err
	}
	version := p.versionParam(params, paramVersion, 1)
	return version, p.err()
}

// readObject keeps the numbers as written, so that an integer keeps every digit.
func readObject(body io.Reader) (map[string]any, error) {
	decoder := json.NewDecoder(body)
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, bodyError(err)
	}
	switch _, err := decoder.Token(); {
	case err == nil:
		return nil, bodyError(errors.New("more than one value in the body"))
	case !errors.Is(err, io.EOF):
		return nil, bodyError(err)
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, bodyError(errors.New("the body is not an object"))
	}
	return object, nil
}

// bodyError is why a body is not what was expected; one over the limit stays so.
func bodyError(cause error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(cause, &tooLarge) {
		return cause
	}
	var p problems
	p.wrongType("", "object")
	return errors.Join(cause, p.err())
}
