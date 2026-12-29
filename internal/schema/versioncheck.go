package schema

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// versionReserved are the prefixes no name of a version takes; a component's table keeps its own.
var versionReserved = []string{"sqlite_", "_"}

// VersionChange freezes, replaces, deletes or retires versions of the API.
type VersionChange struct {
	Name string          // "" freezes the current one
	Put  *VersionContent // what replaces that of Name, its deprecation time aside
	// Deprecated says whether Name is deprecated once replaced.
	Deprecated bool
	Drop       bool
	Retire     *Retirement // several versions at once, without a Name
}

func generateVersion(in Instance, change VersionChange) (*Effect, []Problem, error) {
	switch {
	case change.Retire != nil:
		return retireVersions(in, *change.Retire)
	case change.Name == "":
		return freezeVersion(in), nil, nil
	case change.Drop:
		return versionEffect(change.Name, nil), nil, nil
	case change.Put == nil:
		return nil, []Problem{{Path: "tables", Code: CodeRequired}}, nil
	}
	content := VersionContent{On: change.Put.On, Tables: normalizedTables(change.Put.Tables)}
	c := &checker{}
	c.versionNames(content.Tables)
	c.versionTargets(in, content.Tables)
	if len(c.problems) > 0 {
		return nil, c.problems, nil
	}
	current, _ := versionNamed(in.Versions, change.Name)
	if change.Deprecated {
		content.DeprecatedAt = current.DeprecatedAt
		if content.DeprecatedAt == nil {
			content.DeprecatedAt = deprecationTime(in.Now)
		}
	}
	if sameJSON(current.VersionContent, content) {
		return &Effect{}, nil, nil
	}
	return versionEffect(change.Name, &content), nil, nil
}

// freezeVersion keeps the current version as the tables are: those served, under their own names.
func freezeVersion(in Instance) *Effect {
	name := VersionName(in.LastVersion + 1)
	effect := versionEffect(name, &VersionContent{On: true, Tables: servedTables(in)})
	effect.Created = name
	return effect
}

func versionEffect(name string, content *VersionContent) *Effect {
	return &Effect{Block: &Block{versions: map[string]*VersionContent{name: content}}}
}

// servedTables are the tables whose API is on, with their fields under their own names. A name
// no version may give, which only a component's file can make, is left out.
func servedTables(in Instance) []VersionTable {
	tables := []VersionTable{}
	for _, name := range slices.Sorted(maps.Keys(in.Tables)) {
		table := in.Tables[name].Table
		if !table.API || !givable(name) {
			continue
		}
		served := VersionTable{Name: name, Table: name, Fields: []VersionField{}}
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
