package api

import (
	"maps"
	"net/http"
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	paramName    = "name"
	paramPrivate = "private"
	paramURL     = "url"

	wantedString  = "string"
	wantedBoolean = "boolean"

	maxNameLength = 255
)

// FileChange is what changes of a file, one of name, private, url and columns at least.
type FileChange struct {
	Version int     `json:"_version"`
	Name    *string `json:"name,omitempty"`
	Private *bool   `json:"private,omitempty"`
	URL     *string `json:"url,omitempty"`
	// Columns corrects the types of the columns of a CSV, null giving back the type found.
	Columns map[string]*string `json:"columns,omitempty"`
}

// NewLink is the address of a page or of a video to record as a file.
type NewLink struct {
	URL     string `json:"url"`
	Name    string `json:"name"`
	Private bool   `json:"private,omitempty"`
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

// newLink reads the body of a link sent.
func newLink(r *http.Request) (store.NewFile, error) {
	var file store.NewFile
	values, err := writtenBody(r)
	if err != nil {
		return file, err
	}
	var p problems
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if key != paramURL && key != paramName && key != paramPrivate {
			p.Unknown(key)
		}
	}
	for _, key := range []string{paramURL, paramName} {
		if _, present := values[key]; !present {
			p.Add(key, schema.CodeRequired, nil)
		}
	}
	if address := bodyValue[string](&p, values, paramURL, wantedString); address != nil {
		file.Source = p.link(*address)
	}
	if name := bodyValue[string](&p, values, paramName, wantedString); name != nil {
		p.fileName(*name)
		file.Name = *name
	}
	if private := bodyValue[bool](&p, values, paramPrivate, wantedBoolean); private != nil {
		file.Private = *private
	}
	return file, p.err()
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
	version := p.wholeNumber(paramVersion, given, present, 1)
	changed := false
	for _, key := range slices.Sorted(maps.Keys(values)) {
		switch key {
		case paramVersion:
			continue
		case paramName:
			if edit.Name = bodyValue[string](&p, values, key, wantedString); edit.Name != nil {
				p.fileName(*edit.Name)
			}
		case paramPrivate:
			edit.Private = bodyValue[bool](&p, values, key, wantedBoolean)
		case paramURL:
			if address := bodyValue[string](&p, values, key, wantedString); address != nil {
				edit.Source = p.link(*address)
			}
		case schema.FileColumns:
			edit.Columns = p.corrections(values)
		default:
			p.Unknown(key)
			continue
		}
		changed = true
	}
	if !changed {
		p.Add(paramName, schema.CodeRequired, nil)
	}
	return version, edit, p.err()
}

// bodyValue reads a key of a body, nil when it is absent or, noted, of another type.
func bodyValue[T any](p *problems, values map[string]any, key, wanted string) *T {
	given, present := values[key]
	if !present {
		return nil
	}
	value, ok := given.(T)
	if !ok {
		p.wrongType(key, wanted)
		return nil
	}
	return &value
}

// link reads an address, nil when, noted, it is none.
func (p *problems) link(address string) store.FileSource {
	link, problem := files.ReadLink(address)
	if problem != nil {
		p.Add(problem.Path, problem.Code, problem.Params)
		return nil
	}
	return link
}

func (p *problems) fileName(name string) {
	switch length := utf8.RuneCountInString(name); {
	case !utf8.ValidString(name) || slices.ContainsFunc([]rune(name), unicode.IsControl):
		p.Add(paramName, schema.CodePattern, nil)
	case length == 0:
		p.Add(paramName, schema.CodeMin, map[string]any{keyMin: 1})
	case length > maxNameLength:
		p.Add(paramName, schema.CodeMax, map[string]any{keyMax: maxNameLength})
	}
}
