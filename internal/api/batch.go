package api

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	keyWrites = "writes"
	keyOp     = "op"
	keyTable  = "table"
	keyMin    = "min"
	keyMax    = "max"
	keyID     = "id"
	keyValues = "values"
)

// writeKeys is what a write of one operation takes beside op.
type writeKeys struct {
	required, optional []string
}

var keysByOp = map[store.Op]writeKeys{
	store.Create: {required: []string{keyTable, keyValues}, optional: []string{keyID}},
	store.Update: {required: []string{keyTable, keyID, paramVersion, keyValues}},
	store.Delete: {required: []string{keyTable, keyID, paramVersion}},
}

// anyOpKeys is what is checked of a write whose operation is not known.
var anyOpKeys = writeKeys{required: []string{keyTable}, optional: []string{keyID, paramVersion, keyValues}}

// batchWrites turns the body of a batch into its writes, or tells all that is missing or out of place.
func batchWrites(body map[string]any) ([]store.Write, error) {
	var p problems
	for _, name := range slices.Sorted(maps.Keys(body)) {
		if name != keyWrites {
			p.Unknown(name)
		}
	}
	given, present := body[keyWrites]
	list, isList := given.([]any)
	var writes []store.Write
	switch {
	case !present:
		p.Add(keyWrites, schema.CodeRequired, nil)
	case !isList:
		p.wrongType(keyWrites, "list")
	case len(list) == 0:
		p.Add(keyWrites, schema.CodeMin, map[string]any{keyMin: 1})
	case len(list) > rules.MaxBatchWrites:
		p.Add(keyWrites, schema.CodeMax, map[string]any{keyMax: rules.MaxBatchWrites})
	default:
		for i, element := range list {
			writes = append(writes, p.write(writePath(i), element))
		}
	}
	return writes, p.err()
}

func writePath(rank int) string {
	return fmt.Sprintf("%s[%d]", keyWrites, rank)
}

func (p *problems) write(path string, element any) store.Write {
	fields, ok := element.(map[string]any)
	if !ok {
		p.wrongType(path, "object")
		return store.Write{}
	}
	write := store.Write{Op: p.op(path, fields)}
	keys, known := keysByOp[write.Op]
	if !known {
		keys = anyOpKeys
	}
	for _, key := range []string{keyTable, keyID, paramVersion, keyValues} {
		value, present := fields[key]
		required := slices.Contains(keys.required, key)
		switch {
		case !present && required:
			p.Add(path+"."+key, schema.CodeRequired, nil)
		case present && !required && !slices.Contains(keys.optional, key):
			p.Unknown(path + "." + key)
		case present:
			p.writeKey(&write, path, key, value)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if !slices.Contains([]string{keyOp, keyTable, keyID, paramVersion, keyValues}, key) {
			p.Unknown(path + "." + key)
		}
	}
	if id, given := fields[keyID]; given && write.Op == store.Create && write.Values != nil {
		write.Values[keyID] = id
	}
	return write
}

func (p *problems) op(path string, fields map[string]any) store.Op {
	given, present := fields[keyOp]
	text, _ := given.(string)
	op := store.Op(text)
	_, known := keysByOp[op]
	switch {
	case !present:
		p.Add(path+"."+keyOp, schema.CodeRequired, nil)
	case !known:
		p.Add(path+"."+keyOp, schema.CodeValues,
			map[string]any{"values": []store.Op{store.Create, store.Update, store.Delete}})
	}
	return op
}

// writeKey reads one key of a write into it.
func (p *problems) writeKey(write *store.Write, path, key string, value any) {
	at := path + "." + key
	text, isText := value.(string)
	switch key {
	case keyTable, keyID:
		switch {
		case !isText:
			p.wrongType(at, string(schema.Text))
		case key == keyTable:
			write.Table = text
		default:
			write.ID = text
		}
	case paramVersion:
		write.Version = p.wholeNumber(at, value, true, 1)
	case keyValues:
		values, ok := value.(map[string]any)
		if !ok {
			p.wrongType(at, "object")
			return
		}
		if _, given := values[keyID]; given {
			p.Add(path+"."+keyID, schema.CodeReadOnly, nil)
		}
		write.Values = values
	}
}

// inBatch names the write of a failure in the paths of its problems.
func inBatch(err error) error {
	var failed *store.WriteError
	if !errors.As(err, &failed) {
		return err
	}
	path := writePath(failed.Index)
	var p problems
	var invalid *store.InvalidError
	switch {
	case errors.Is(err, store.ErrNoTable):
		p.Unknown(path + "." + keyTable)
	case errors.As(err, &invalid):
		for _, problem := range invalid.Problems {
			p.Add(path+"."+problem.Path, problem.Code, problem.Params)
		}
	default:
		return err
	}
	return p.err()
}
