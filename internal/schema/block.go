package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
)

// Block is what one JSON of rules says: the comment of a component file, or a change.
type Block struct {
	tables    map[string]tableBlock
	functions map[string]*FunctionAccess
	versions  map[string]*VersionContent // by qualified name, nil for one deleted
}

// tableBlock holds the keys a block says: nil is left out, a JSON null withdraws.
type tableBlock struct {
	fields, api, public, roles, realtime, allows *entry
}

type entry struct {
	fields   map[string]fieldBlock
	api      bool
	public   *publicBlock
	roles    map[string]Right
	realtime bool
	allows   []string // what the main API allows, nil for all
}

type fieldBlock struct {
	typ      Type
	pattern  *string
	min, max *float64
	values   []any
	target   *string
	onDelete *OnDelete
	accept   []string
	shape    *Shape
	srid     *float64
	was      *string // the former name of a list renamed, read once as it is applied
}

type publicBlock struct {
	fields []string
	where  map[string]any
}

// DecodeBlock reads the JSON of a block; unknown keys and trailing data are refused.
func DecodeBlock(data []byte) (*Block, error) {
	top, err := object(data, "tables", "functions", "versions")
	if err != nil {
		return nil, err
	}
	block := &Block{tables: map[string]tableBlock{}, functions: map[string]*FunctionAccess{}}
	if block.tables, err = each(top["tables"], "table", decodeTable); err != nil {
		return nil, err
	}
	if block.functions, err = each(top["functions"], "function", decodeFunction); err != nil {
		return nil, err
	}
	if block.versions, err = each(top["versions"], "version", decodeVersion); err != nil {
		return nil, err
	}
	for name := range block.versions {
		if !validVersionName(name) {
			return nil, fmt.Errorf("version %q: no name of a version", name)
		}
	}
	return block, nil
}

// Versions are the versions the block changes, by qualified name, nil for one deleted.
func (b *Block) Versions() map[string]*VersionContent {
	if b == nil {
		return nil
	}
	return b.versions
}

// SetVersions has the block say these versions of the API.
func (b *Block) SetVersions(versions map[string]*VersionContent) {
	b.versions = versions
}

// object reads one JSON object holding only the allowed keys; no key allows any.
func object(data []byte, allowed ...string) (map[string]json.RawMessage, error) {
	var keys map[string]json.RawMessage
	if err := decode(data, &keys); err != nil {
		return nil, err
	}
	if keys == nil {
		return nil, errors.New("an object is expected")
	}
	for key := range keys {
		if len(allowed) > 0 && !slices.Contains(allowed, key) {
			return nil, fmt.Errorf("unknown key %q", key)
		}
	}
	return keys, nil
}

func decode(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("data after the JSON value")
	}
	return nil
}

// each decodes the members of an object, which may be left out.
func each[T any](data json.RawMessage, what string, read func(json.RawMessage) (T, error)) (map[string]T, error) {
	all := map[string]T{}
	if data == nil {
		return all, nil
	}
	members, err := object(data)
	if err != nil {
		return nil, fmt.Errorf("%ss: %w", what, err)
	}
	for name, member := range members {
		if all[name], err = read(member); err != nil {
			return nil, fmt.Errorf("%s %q: %w", what, name, err)
		}
	}
	return all, nil
}

func isNull(data json.RawMessage) bool {
	return string(data) == "null"
}

// value decodes a key that may be left out, and may not be null.
func value(keys map[string]json.RawMessage, key string, target any) error {
	data, set := keys[key]
	if !set {
		return nil
	}
	if isNull(data) {
		return fmt.Errorf("%s: null", key)
	}
	if err := decode(data, target); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

// ListRename is a list a block renames.
type ListRename struct{ Table, Was, Name string }

// ListRenames returns the lists a block renames, by table then name.
func (b *Block) ListRenames() []ListRename {
	if b == nil {
		return nil
	}
	var renames []ListRename
	for _, table := range slices.Sorted(maps.Keys(b.tables)) {
		if said := b.tables[table].fields; said != nil {
			for _, name := range slices.Sorted(maps.Keys(said.fields)) {
				if was := said.fields[name].was; was != nil {
					renames = append(renames, ListRename{Table: table, Was: *was, Name: name})
				}
			}
		}
	}
	return renames
}
