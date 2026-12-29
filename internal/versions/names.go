// Package versions translates, at the edge of the API, between the names a version of it gives and
// those of the tables (ADR-0034).
package versions

import (
	"github.com/amauryval/amer/internal/schema"
)

// unknown starts the name the storage is asked for in place of one the version does not give: no
// table or field holds it, and the answer gets the name as asked back.
const unknown = "\x00"

// Names are those of one version over one state of the schema.
type Names struct {
	schema  *schema.Schema
	content schema.VersionContent
}

// Of returns the names of a version of an API, false when it keeps none, does not exist or is
// switched off.
func Of(s *schema.Schema, api, version string) (Names, bool) {
	served, ok := s.ServedVersion(api, version)
	return Names{schema: s, content: served.VersionContent}, ok
}

// ofTables are the names of the main API as it follows the tables: every table under its own, one
// it serves allowing what it says.
func ofTables(s *schema.Schema) Names {
	content := schema.VersionContent{On: true}
	for name, def := range s.Tables {
		served := schema.VersionTable{Name: name, Table: name}
		if def.API {
			served.Allows = def.Allows
		}
		for _, field := range def.Fields {
			served.Fields = append(served.Fields, schema.VersionField{Name: field.Name, Field: field.Name})
		}
		content.Tables = append(content.Tables, served)
	}
	return Names{schema: s, content: content}
}

// table is one table as the version serves it, the system fields under their own names.
type table struct {
	real   string
	fields map[string]string // real by served name
	served map[string]string // served by real name
}

func newTable(served schema.VersionTable) table {
	t := table{real: served.Table, fields: map[string]string{}, served: map[string]string{}}
	for _, name := range schema.SystemColumns {
		t.fields[name], t.served[name] = name, name
	}
	for _, field := range served.Fields {
		t.fields[field.Name], t.served[field.Field] = field.Field, field.Name
	}
	return t
}

// asked is the table of a served name; a name the version does not give is one no table holds.
func (n Names) asked(name string) table {
	if served, ok := n.content.Table(name); ok {
		return newTable(served)
	}
	return newTable(schema.VersionTable{Table: unknown + name})
}

// read is the table of a served name being read: one not to be read is as one not served.
func (n Names) read(name string) table {
	if served, ok := n.content.Table(name); ok && !served.Allowing(schema.OpRead) {
		return newTable(schema.VersionTable{Table: unknown + name})
	}
	return n.asked(name)
}

// of is how the table of that real name is served.
func (n Names) of(real string) (table, string, bool) {
	served, ok := n.content.Serving(real)
	if !ok {
		return table{}, "", false
	}
	return newTable(served), served.Name, true
}

// tableName is the served name of a table, its real one when the version has none.
func (n Names) tableName(real string) string {
	if _, name, ok := n.of(real); ok {
		return name
	}
	return real
}

func (t table) realField(name string) string {
	if real, ok := t.fields[name]; ok {
		return real
	}
	return unknown + name
}

// servedField is the name a refusal gives: that asked for an unknown one, the served one, or else
// the real one.
func (t table) servedField(real string) string {
	if asked, ok := cutUnknown(real); ok {
		return asked
	}
	if name, ok := t.served[real]; ok {
		return name
	}
	return real
}
