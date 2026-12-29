package store

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
)

// structure is the content of the tables and of the functions' access, whatever the text of its SQL:
// by name, each written one way.
type structure map[string]string

type tableContent struct {
	Columns    []schema.Column
	Indexes    []schema.Index
	Definition schema.Definition
	Opaque     bool
}

func readStructure(ctx context.Context, db querier) (structure, error) {
	current, err := resolveSchema(ctx, db)
	if err != nil {
		return nil, err
	}
	existing, err := describeExisting(ctx, db, current)
	if err != nil {
		return nil, err
	}
	content := structure{}
	for name, table := range existing {
		if content["table "+name], err = written(contentOf(table)); err != nil {
			return nil, err
		}
	}
	for name, access := range current.schema.Functions {
		if content["function "+name], err = written(access); err != nil {
			return nil, err
		}
	}
	return content, content.addVersions(current.schema)
}

func (s structure) addVersions(current *schema.Schema) (err error) {
	for _, version := range current.Kept() {
		if s["version "+version.Name], err = written(version.VersionContent); err != nil {
			return err
		}
	}
	if current.LastVersion > 0 {
		s["version last"] = strconv.Itoa(current.LastVersion)
	}
	for api, number := range current.Numbers {
		s["version last "+api] = strconv.Itoa(number)
	}
	return nil
}

// contentOf leaves out the order of the columns, which is not part of a definition.
func contentOf(existing schema.Existing) tableContent {
	content := tableContent{Columns: slices.Clone(existing.Columns), Indexes: slices.Clone(existing.Indexes),
		Definition: existing.Definition(), Opaque: existing.Opaque}
	slices.SortFunc(content.Columns, func(a, b schema.Column) int { return cmp.Compare(a.Name, b.Name) })
	for i := range content.Indexes {
		// SQLite numbers the indexes of a table's own constraints as they are written.
		if !content.Indexes[i].Declared {
			content.Indexes[i].Name = ""
		}
	}
	slices.SortFunc(content.Indexes, func(a, b schema.Index) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), slices.Compare(a.Columns, b.Columns))
	})
	slices.SortFunc(content.Definition.Fields, func(a, b schema.FieldDefinition) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(content.Definition.Indexes, func(a, b schema.IndexDefinition) int {
		return slices.Compare(a.Fields, b.Fields)
	})
	return content
}

func written(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("compare the structure: %w", err)
	}
	return string(data), nil
}

// firstDifference names the first table, or function, that differs, "" when none does.
func (s structure) firstDifference(other structure) string {
	names := slices.Concat(slices.Collect(maps.Keys(s)), slices.Collect(maps.Keys(other)))
	slices.Sort(names)
	// "table …" sorts after "function …": backwards, the tables are told first.
	different := ""
	for _, name := range names {
		if s[name] != other[name] && (different == "" || name[0] == 't' && different[0] != 't') {
			different = name
		}
	}
	return different
}
