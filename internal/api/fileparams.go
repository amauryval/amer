package api

import (
	"maps"
	"net/http"
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	paramName    = "name"
	paramPrivate = "private"

	maxNameLength = 255
)

// FileChange is what changes of a file, one of name and private at least.
type FileChange struct {
	Version int     `json:"_version"`
	Name    *string `json:"name,omitempty"`
	Private *bool   `json:"private,omitempty"`
}

// newFile reads the query of a file sent.
func newFile(r *http.Request) (store.NewFile, error) {
	var p problems
	params, err := p.query(r, paramName, paramPrivate)
	if err != nil {
		return store.NewFile{}, err
	}
	name, present := p.single(params, paramName)
	if present {
		p.fileName(name)
	} else {
		p.Add(paramName, schema.CodeRequired, nil)
	}
	private := p.boolParam(params, paramPrivate)
	return store.NewFile{Name: name, Private: private}, p.err()
}

// fileEdit reads the body of a change of a file.
func fileEdit(r *http.Request) (int64, store.FileEdit, error) {
	var edit store.FileEdit
	values, err := writtenBody(r)
	if err != nil {
		return 0, edit, err
	}
	var p problems
	given, present := values[paramVersion]
	version := p.version(paramVersion, given, present, 1)
	for _, key := range slices.Sorted(maps.Keys(values)) {
		switch key {
		case paramVersion:
		case paramName:
			if name, ok := values[key].(string); ok {
				p.fileName(name)
				edit.Name = &name
			} else {
				p.wrongType(key, "string")
			}
		case paramPrivate:
			if private, ok := values[key].(bool); ok {
				edit.Private = &private
			} else {
				p.wrongType(key, "boolean")
			}
		default:
			p.Unknown(key)
		}
	}
	_, named := values[paramName]
	if _, marked := values[paramPrivate]; !named && !marked {
		p.Add(paramName, schema.CodeRequired, nil)
	}
	return version, edit, p.err()
}

func (p *problems) fileName(name string) {
	switch length := utf8.RuneCountInString(name); {
	case !utf8.ValidString(name) || slices.ContainsFunc([]rune(name), unicode.IsControl):
		p.Add(paramName, schema.CodePattern, nil)
	case length == 0:
		p.Add(paramName, schema.CodeMin, map[string]any{keyMin: 1})
	case length > maxNameLength:
		p.Add(paramName, schema.CodeMax, map[string]any{"max": maxNameLength})
	}
}
