package schema

import (
	"regexp"
	"slices"
	"strings"
)

// TableRename is a table taking another name.
type TableRename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// generateRename changes the table under its former name, then renames it.
func generateRename(in Instance, to string, given *Definition) (*Effect, []Problem, error) {
	from := given.Was
	if _, known := in.Tables[from]; !known {
		return nil, []Problem{{Path: "was", Code: CodeUnknown}}, nil
	}
	if in.Component(from) != "" {
		return nil, nil, &ComponentTableError{Table: from}
	}
	c := &checker{}
	c.tableName(in, to, from)
	effect, problems, err := generatePut(c, in, from, to, towardItself(*given, from, to))
	if effect != nil {
		effect.Rename = &TableRename{From: from, To: to}
	}
	return effect, problems, err
}

// towardItself names by the former name the relations of the definition to the table renamed.
func towardItself(given Definition, from, to string) *Definition {
	given.Fields = slices.Clone(given.Fields)
	for i := range given.Fields {
		if given.Fields[i].Table == to {
			given.Fields[i].Table = from
		}
	}
	return &given
}

// RenameIndexes writes again, under the new name of their table, the indexes the engine named
// after the former one. names holds every name the database gives a table or an index.
func RenameIndexes(rename TableRename, indexes []Index, names []string) []string {
	taken := map[string]bool{}
	for _, name := range names {
		taken[strings.ToLower(name)] = true
	}
	derived := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(rename.From) + `_.+_(idx|key)(_\d+)?$`)
	var statements []string
	for _, index := range indexes {
		if !index.Declared || !plainIndex(index) || !derived.MatchString(index.Name) {
			continue
		}
		delete(taken, strings.ToLower(index.Name))
		name := freeName(taken, rename.To, &wantedIndex{unique: index.Unique, columns: index.Columns})
		statements = append(statements, "DROP INDEX "+Quote(index.Name),
			createIndex(name, rename.To, index.Unique, index.Columns))
	}
	return statements
}
