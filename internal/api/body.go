package api

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const paramVersion = "_version"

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

// version reads the version a write was made from, 1 at least.
func (p *problems) version(path string, given any, present bool) int64 {
	if !present {
		p.Add(path, schema.CodeRequired, nil)
		return 0
	}
	number, isNumber := given.(json.Number)
	// Out of range, the number parsed is the furthest one of its sign.
	version, err := strconv.ParseInt(string(number), 10, 64)
	switch {
	case !isNumber || err != nil && !errors.Is(err, strconv.ErrRange):
		p.wrongType(path, string(schema.Integer))
	case version < 1:
		p.Add(path, schema.CodeMin, map[string]any{"min": 1})
	}
	return version
}

// unknownParams refuses every parameter of the query but those named.
func (p *problems) unknownParams(params map[string][]string, named ...string) {
	for _, name := range slices.Sorted(maps.Keys(params)) {
		if !slices.Contains(named, name) {
			p.Unknown(name)
		}
	}
}

// writtenBody reads the body of a write, a JSON object alone, on a route taking no parameter.
func writtenBody(r *http.Request) (map[string]any, error) {
	params, err := queryParams(r)
	if err != nil {
		return nil, err
	}
	var p problems
	p.unknownParams(params)
	if err := p.err(); err != nil {
		return nil, err
	}
	return readObject(r.Body)
}

// queryVersion reads the version of a delete, its only parameter.
func queryVersion(r *http.Request) (int64, error) {
	params, err := queryParams(r)
	if err != nil {
		return 0, err
	}
	var p problems
	p.unknownParams(params, paramVersion)
	given, present := params[paramVersion]
	if len(given) > 1 {
		p.Add(paramVersion, schema.CodeDuplicate, nil)
	}
	var text string
	if present {
		text = given[0]
	}
	version := p.version(paramVersion, json.Number(text), present)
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
