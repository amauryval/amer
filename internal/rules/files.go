package rules

import (
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

var filesTable = schema.Quote(schema.FilesTable)

// holder is one field of a table that may hold files.
type holder struct {
	table *schema.Table
	field *schema.Field
}

func holders(s *schema.Schema) []holder {
	var all []holder
	for _, name := range slices.Sorted(maps.Keys(s.Tables)) {
		for _, field := range s.Tables[name].Fields {
			if field.Type.HoldsFiles() {
				all = append(all, holder{s.Tables[name], field})
			}
		}
	}
	return all
}

// holds is whether a record meeting the conditions holds the file of the outer query.
func (h holder) holds(conditions []clause) clause {
	table, id := schema.Quote(h.table.Name), filesTable+"."+schema.Quote(schema.ColumnID)
	where := every(conditions)
	if !h.field.Type.IsList() {
		return clause{sql: "EXISTS (SELECT 1 FROM " + table + " WHERE " + table + "." + schema.Quote(h.field.Name) +
			" = " + id + " AND " + where.sql + ")", args: where.args}
	}
	sql := "EXISTS (SELECT 1 FROM " + schema.Quote(schema.LinkTable(h.table.Name, h.field.Name)) +
		" AS _link WHERE _link.target = " + id
	if len(conditions) > 0 {
		sql += " AND _link.record IN (SELECT " + schema.Quote(schema.ColumnID) + " FROM " + table +
			" WHERE " + where.sql + ")"
	}
	return clause{sql: sql + ")", args: where.args}
}

// shown reports whether a visitor reads the field, of the records their view opens.
func (h holder) shown() bool {
	return h.table.API && h.table.Public != nil && slices.Contains(h.table.Public.Fields, h.field.Name)
}

func held(s *schema.Schema) clause {
	var all []clause
	for _, h := range holders(s) {
		all = append(all, h.holds(nil))
	}
	return some(all)
}

func fileColumn(name string) string {
	return filesTable + "." + schema.Quote(name)
}

// Files returns what the caller reads of the files: those a record they read holds in a field they
// read, and those they sent that nothing holds.
func Files(s *schema.Schema, who Who) *View {
	v := &View{table: schema.FilesTable, byName: map[string]*schema.Field{}}
	for _, column := range systemColumns {
		v.add(schema.SystemField(column))
	}
	for _, field := range schema.FileRecords().Fields {
		if field.Served() {
			v.add(field)
		}
	}
	if !who.Administrator {
		v.where = []clause{openFiles(s, who)}
	}
	return v
}

// openFiles is the one condition of who may open a file, the administrator aside.
func openFiles(s *schema.Schema, who Who) clause {
	var ways, public []clause
	for _, h := range holders(s) {
		switch {
		case who.whole(h.table):
			ways = append(ways, h.holds(nil))
		case h.shown():
			public = append(public, h.holds(publicWhere(h.table.Public)))
		}
	}
	if len(public) > 0 {
		open := clause{sql: fileColumn(schema.FilePrivate) + " = 0"}
		ways = append(ways, every([]clause{open, some(public)}))
	}
	if who.SignedIn() {
		unheld := held(s)
		sent := clause{sql: fileColumn(schema.FileSender) + " = ?", args: []any{who.ID}}
		ways = append(ways, every([]clause{sent, {sql: "NOT " + unheld.sql, args: unheld.args}}))
	}
	return some(ways)
}

// Target returns what the caller reads of a table a field points at, the files' included.
func Target(s *schema.Schema, name string, who Who) (*View, bool) {
	if name == schema.FilesTable {
		return Files(s, who), true
	}
	return Read(s, name, who)
}

// SendsFiles reports whether who sends files: they write a table with a file field.
func SendsFiles(s *schema.Schema, who Who) bool {
	return who.Administrator || slices.ContainsFunc(holders(s), func(h holder) bool { return Writes(who, h.table) })
}

// Holding is one field that may hold a file, asked about one of them.
type Holding struct {
	Table string
	Field *schema.Field
	Held  Statement  // finds the file when a record holds it in the field
	Shown *Statement // the same for a record a visitor reads, private aside; nil when they read none
}

// Holdings asks each file field about the file of that id.
func Holdings(s *schema.Schema, id string) []Holding {
	found := func(holds clause) Statement {
		where := every([]clause{{sql: fileColumn(schema.ColumnID) + " = ?", args: []any{id}}, holds})
		return Statement{SQL: "SELECT 1 FROM " + filesTable + " WHERE " + where.sql, Args: where.args}
	}
	var all []Holding
	for _, h := range holders(s) {
		holding := Holding{Table: h.table.Name, Field: h.field, Held: found(h.holds(nil))}
		if h.shown() {
			shown := found(h.holds(publicWhere(h.table.Public)))
			holding.Shown = &shown
		}
		all = append(all, holding)
	}
	return all
}

// Held is the condition that a record holds a file, in a statement over the files.
func Held(s *schema.Schema) Statement {
	holding := held(s)
	return Statement{SQL: "(" + holding.sql + ")", Args: holding.args}
}
