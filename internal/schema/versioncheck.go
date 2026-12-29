package schema

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// versionReserved are the prefixes no name of a version takes; a component's table keeps its own.
var versionReserved = []string{"sqlite_", "_"}

// VersionChange freezes, replaces, deletes or retires versions of an API, makes, renames or deletes
// a named API, or sets what the main one allows.
type VersionChange struct {
	API  string          // "" is the main one
	Name string          // a frozen version, "" the current one, or the API itself when dropped
	Put  *VersionContent // what replaces that of Name, its deprecation time aside
	// Create makes the named API, Put being what its current version serves.
	Create bool
	// Rename is the new name of a named API, nil when it keeps its own.
	Rename *string
	// Allows is what the main API allows from now on, by table, nil when it is not changed.
	Allows map[string][]string
	// Taken says the name of the API to create or to take is an address of the project.
	Taken bool
	// Deprecated says whether Name is deprecated once replaced.
	Deprecated bool
	Drop       bool
	Retire     *Retirement // several versions at once, without a Name
}

func generateVersion(in Instance, change VersionChange) (*Effect, []Problem, error) {
	switch {
	case change.Create:
		return createAPI(in, change)
	case change.Rename != nil:
		return renameAPI(in, change)
	case change.Allows != nil:
		return allowTables(in, change.Allows)
	}
	history, _ := in.published().history(change.API)
	switch {
	case change.Retire != nil:
		return retireVersions(change.API, history, *change.Retire, in.Now)
	case change.Name == "" && change.Drop:
		return dropAPI(change.API, history), nil, nil
	case change.Name == "" && change.Put == nil:
		return freezeVersion(in, change.API, history), nil, nil
	case change.Drop:
		return versionEffect(QualifiedName(change.API, change.Name), nil), nil, nil
	case change.Put == nil:
		return nil, []Problem{{Path: "tables", Code: CodeRequired}}, nil
	}
	return replaceVersion(in, change, history)
}

// replaceVersion replaces what a version serves; the current one of a named API stays on.
func replaceVersion(in Instance, change VersionChange, history History) (*Effect, []Problem, error) {
	name, current := change.Name, Version{}
	content := VersionContent{On: change.Put.On, Tables: normalizedTables(change.Put.Tables)}
	if name == "" && history.Current != nil {
		name, current, content.On = history.Current.Name, *history.Current, true
	} else {
		current, _ = versionNamed(history.Frozen, name)
	}
	if problems := checkContent(in, content.Tables); len(problems) > 0 {
		return nil, problems, nil
	}
	if change.Deprecated && change.Name != "" {
		content.DeprecatedAt = current.DeprecatedAt
		if content.DeprecatedAt == nil {
			content.DeprecatedAt = deprecationTime(in.Now)
		}
	}
	if sameJSON(current.VersionContent, content) {
		return &Effect{}, nil, nil
	}
	return versionEffect(QualifiedName(change.API, name), &content), nil, nil
}

// checkContent notes what is wrong with the tables of a content, and orders what each allows.
func checkContent(in Instance, tables []VersionTable) []Problem {
	c := &checker{}
	c.versionNames(tables)
	c.versionTargets(in, tables)
	if len(c.problems) == 0 {
		orderAllows(tables)
	}
	return c.problems
}

// freezeVersion keeps the current version: that of the main API as the tables are, that of a named
// one as a copy under the number after the last its name took.
func freezeVersion(in Instance, api string, history History) *Effect {
	name := history.CurrentName()
	written, content := name, VersionContent{On: true}
	if history.Current != nil {
		written = VersionName(max(history.Last, in.Numbers[api]) + 1)
		content = history.Current.VersionContent
	} else {
		content.Tables = MainTables(in.tables())
	}
	effect := versionEffect(QualifiedName(api, written), &content)
	effect.Created = name
	return effect
}

func versionEffect(name string, content *VersionContent) *Effect {
	return &Effect{Block: &Block{versions: map[string]*VersionContent{name: content}}}
}

// MainTables are the tables the main API serves, those whose API is on, with all their fields under
// their own names. A name no version may give, which only a component's file can make, is left out.
func MainTables(all map[string]*Table) []VersionTable {
	tables := []VersionTable{}
	for _, name := range slices.Sorted(maps.Keys(all)) {
		table := all[name]
		if !table.API || !givable(name) {
			continue
		}
		served := VersionTable{Name: name, Table: name, Allows: allowedOn(table), Fields: []VersionField{}}
		for _, field := range table.Fields {
			if givable(field.Name) {
				served.Fields = append(served.Fields, VersionField{Name: field.Name, Field: field.Name})
			}
		}
		tables = append(tables, served)
	}
	return tables
}

func givable(name string) bool {
	c := &checker{}
	c.name("", name, versionReserved)
	return len(c.problems) == 0
}

// versionNames notes what is wrong with the names of a content, whatever the tables are.
func (c *checker) versionNames(tables []VersionTable) {
	names, served := map[string]bool{}, map[string]bool{}
	for i, table := range tables {
		path := fmt.Sprintf("tables.%d", i)
		c.servedName(path+".name", table.Name, names)
		c.servedOnce(path+".table", table.Table, served)
		c.allows(path+".allows", table.Allows)
		fields, taken := map[string]bool{}, map[string]bool{}
		for j, field := range table.Fields {
			at := fmt.Sprintf("%s.fields.%d", path, j)
			c.servedName(at+".name", field.Name, fields)
			c.servedOnce(at+".field", field.Field, taken)
		}
	}
}

// servedName checks a name a version gives, unique among those seen whatever the case.
func (c *checker) servedName(path, name string, seen map[string]bool) {
	if name == "" {
		c.add(path, CodeRequired, nil)
		return
	}
	if !givable(name) {
		c.add(path, CodePattern, map[string]any{"pattern": definedName.String()})
		return
	}
	c.servedOnce(path, name, seen)
}

func (c *checker) servedOnce(path, name string, seen map[string]bool) {
	lower := strings.ToLower(name)
	switch {
	case name == "":
		c.add(path, CodeRequired, nil)
	case seen[lower]:
		c.add(path, CodeDuplicate, nil)
	}
	seen[lower] = true
}

// versionTargets notes the tables and fields served that are not there.
func (c *checker) versionTargets(in Instance, tables []VersionTable) {
	for i, served := range tables {
		existing, known := in.Tables[served.Table]
		if !known {
			if served.Table != "" {
				c.add(fmt.Sprintf("tables.%d.table", i), CodeUnknown, nil)
			}
			continue
		}
		for j, field := range served.Fields {
			if field.Field != "" && existing.Table.Field(field.Field) == nil {
				c.add(fmt.Sprintf("tables.%d.fields.%d.field", i, j), CodeUnknown, nil)
			}
		}
	}
}
