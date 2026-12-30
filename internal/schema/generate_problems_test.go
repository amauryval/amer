package schema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	namePattern = map[string]any{"pattern": `^[a-z][a-z0-9_]*$`}
	allTypes    = []Type{Boolean, Date, Decimal, File, Files, Geometry, Instant, Integer, JSON, Relation, Relations, Text}
	titleFields = `{"fields":[{"name":"title","type":"text"}]`
)

func Test_Generate_Problems(t *testing.T) {
	long := strings.Repeat("f", 61)
	role := strings.Repeat("r", 101)
	cases := []struct {
		name       string
		table      string
		tables     map[string][]Column
		components []string
		adminRole  string
		put        string
		want       []Problem
	}{
		{name: "a table name out of the pattern", table: "1bad", put: titleFields + `}`,
			want: []Problem{{Path: "name", Code: CodePattern, Params: namePattern}}},
		{name: "a table name over 60 characters", table: strings.Repeat("t", 61), put: titleFields + `}`,
			want: []Problem{{Path: "name", Code: CodeMax, Params: map[string]any{"max": 60}}}},
		{name: "a table name with the sqlite_ prefix", table: "sqlite_x", put: titleFields + `}`,
			want: []Problem{{Path: "name", Code: CodeReadOnly}}},
		{name: "a table name with the prefix of a component", table: "shop_x", components: []string{"shop"},
			put: titleFields + `}`, want: []Problem{{Path: "name", Code: CodeReadOnly}}},
		{name: "a table name differing only in case from one in place", table: "items",
			tables: map[string][]Column{"Items": {{Name: "x", Declared: "TEXT"}}}, put: titleFields + `}`,
			want: []Problem{{Path: "name", Code: CodeUnique}}},
		{name: "a field named as a system column", put: `{"fields":[{"name":"id","type":"text"}]}`,
			want: []Problem{{Path: "fields.id", Code: CodeReadOnly}}},
		{name: "a field name over 60 characters", put: `{"fields":[{"name":"` + long + `","type":"text"}]}`,
			want: []Problem{{Path: "fields." + long, Code: CodeMax, Params: map[string]any{"max": 60}}}},
		{name: "a field name out of the pattern", put: `{"fields":[{"name":"Bad","type":"text"}]}`,
			want: []Problem{{Path: "fields.Bad", Code: CodePattern, Params: namePattern}}},
		{name: "a field named twice", put: `{"fields":[{"name":"title","type":"text"},{"name":"title","type":"text"}]}`,
			want: []Problem{{Path: "fields.title", Code: CodeDuplicate}}},
		{name: "a was naming no field in place", table: "items",
			put:  `{"fields":[{"name":"headline","was":"nope","type":"text"}]}`,
			want: []Problem{{Path: "fields.headline.was", Code: CodeUnknown}}},
		{name: "a was given to two fields", table: "items",
			put:  `{"fields":[{"name":"a1","was":"title","type":"text"},{"name":"a2","was":"title","type":"text"}]}`,
			want: []Problem{{Path: "fields.a2.was", Code: CodeDuplicate}}},
		{name: "a type that is none", put: `{"fields":[{"name":"x","type":"blob"}]}`,
			want: []Problem{{Path: "fields.x.type", Code: CodeValues, Params: map[string]any{"values": allTypes}}}},
		{name: "a field without type", put: `{"fields":[{"name":"x"}]}`,
			want: []Problem{{Path: "fields.x.type", Code: CodeValues, Params: map[string]any{"values": allTypes}}}},
		{name: "a relation without table", put: `{"fields":[{"name":"owner","type":"relation"}]}`,
			want: []Problem{{Path: "fields.owner.table", Code: CodeRequired}}},
		{name: "a relation to an unknown table", put: `{"fields":[{"name":"owner","type":"relation","table":"ghost"}]}`,
			want: []Problem{{Path: "fields.owner.table", Code: CodeUnknown}}},
		{name: "a pattern on an integer", put: `{"fields":[{"name":"n","type":"integer","pattern":"a"}]}`,
			want: []Problem{{Path: "fields.n.pattern", Code: CodeUnknown}}},
		{name: "a min on a boolean", put: `{"fields":[{"name":"b","type":"boolean","min":1}]}`,
			want: []Problem{{Path: "fields.b.min", Code: CodeUnknown}}},
		{name: "values on a boolean", put: `{"fields":[{"name":"b","type":"boolean","values":[true]}]}`,
			want: []Problem{{Path: "fields.b.values", Code: CodeUnknown}}},
		{name: "a table on a text", put: `{"fields":[{"name":"t","type":"text","table":"parents"}]}`,
			want: []Problem{{Path: "fields.t.table", Code: CodeUnknown}}},
		{name: "a min over the max", put: `{"fields":[{"name":"n","type":"integer","min":5,"max":1}]}`,
			want: []Problem{{Path: "fields.n.max", Code: CodeMin, Params: map[string]any{"min": float64(5)}}}},
		{name: "a pattern that does not compile", put: `{"fields":[{"name":"t","type":"text","pattern":"("}]}`,
			want: []Problem{{Path: "fields.t.pattern", Code: CodePattern, Params: map[string]any{"pattern": "("}}}},
		{name: "on_delete empty on a required relation",
			put:  `{"fields":[{"name":"o","type":"relation","table":"parents","required":true,"on_delete":"empty"}]}`,
			want: []Problem{{Path: "fields.o.on_delete", Code: CodeRequired}}},
		{name: "an unknown on_delete",
			put: `{"fields":[{"name":"o","type":"relation","table":"parents","on_delete":"drop"}]}`,
			want: []Problem{{Path: "fields.o.on_delete", Code: CodeValues,
				Params: map[string]any{"values": []OnDelete{Refuse, Cascade, Empty}}}}},
		{name: "empty values", put: `{"fields":[{"name":"t","type":"text","values":[]}]}`,
			want: []Problem{{Path: "fields.t.values", Code: CodeRequired}}},
		{name: "values of the wrong type", put: `{"fields":[{"name":"n","type":"integer","values":["x"]}]}`,
			want: []Problem{{Path: "fields.n.values", Code: CodeType, Params: map[string]any{"type": "integer"}}}},
		{name: "a required list", put: `{"fields":[{"name":"tags","type":"relations","table":"parents","required":true}]}`,
			want: []Problem{{Path: "fields.tags", Code: CodeUnknown}}},
		{name: "a default on a list", put: `{"fields":[{"name":"tags","type":"relations","table":"parents","default":"x"}]}`,
			want: []Problem{{Path: "fields.tags", Code: CodeUnknown}}},
		{name: "a default of the wrong type", put: `{"fields":[{"name":"n","type":"integer","default":"x"}]}`,
			want: []Problem{{Path: "fields.n.default", Code: CodeType, Params: map[string]any{"type": "integer"}}}},
		{name: "a default breaking the min", put: `{"fields":[{"name":"n","type":"integer","min":5,"default":1}]}`,
			want: []Problem{{Path: "fields.n.default", Code: CodeMin, Params: map[string]any{"min": float64(5)}}}},
		{name: "a new default on a relation", table: "items",
			put:  `{"fields":[{"name":"o2","type":"relation","table":"parents","default":"p1"}]}`,
			want: []Problem{{Path: "fields.o2.default", Code: CodeUnknown}}},
		{name: "a required field added without default", table: "items",
			put:  `{"fields":[{"name":"req","type":"text","required":true}]}`,
			want: []Problem{{Path: "fields.req.default", Code: CodeRequired}}},
		{name: "a required relation added", table: "items",
			put:  `{"fields":[{"name":"o2","type":"relation","table":"parents","required":true}]}`,
			want: []Problem{{Path: "fields.o2.required", Code: CodeRequired}}},
		{name: "an index without fields", put: titleFields + `,"indexes":[{"fields":[]}]}`,
			want: []Problem{{Path: "indexes.0", Code: CodeRequired}}},
		{name: "an index on an unknown field", put: titleFields + `,"indexes":[{"fields":["nope"]}]}`,
			want: []Problem{{Path: "indexes.0", Code: CodeUnknown}}},
		{name: "an index on a list", put: `{"fields":[{"name":"tags","type":"relations","table":"parents"}],` +
			`"indexes":[{"fields":["tags"]}]}`, want: []Problem{{Path: "indexes.0", Code: CodeUnknown}}},
		{name: "an index repeated", put: titleFields + `,"indexes":[{"fields":["title"]},{"fields":["title"]}]}`,
			want: []Problem{{Path: "indexes.1", Code: CodeDuplicate}}},
		{name: "a field repeated in an index", put: titleFields + `,"indexes":[{"fields":["title","title"]}]}`,
			want: []Problem{{Path: "indexes.0", Code: CodeDuplicate}}},
		{name: "a single-field unique index", put: titleFields + `,"indexes":[{"fields":["title"],"unique":true}]}`,
			want: []Problem{{Path: "indexes.0", Code: CodeDuplicate}}},
		{name: "a public field unknown", put: titleFields + `,"public":{"fields":["nope"]}}`,
			want: []Problem{{Path: "public.fields.nope", Code: CodeUnknown}}},
		{name: "a public where on an unknown field", put: titleFields + `,"public":{"where":{"nope":"x"}}}`,
			want: []Problem{{Path: "public.where.nope", Code: CodeUnknown}}},
		{name: "a public where value of the wrong type",
			put:  `{"fields":[{"name":"count","type":"integer"}],"public":{"where":{"count":"x"}}}`,
			want: []Problem{{Path: "public.where.count", Code: CodeType, Params: map[string]any{"type": "integer"}}}},
		{name: "a public where on a list",
			put:  `{"fields":[{"name":"tags","type":"relations","table":"parents"}],"public":{"where":{"tags":["x"]}}}`,
			want: []Problem{{Path: "public.where.tags", Code: CodeType, Params: map[string]any{"type": "relations"}}}},
		{name: "a role without a name", put: titleFields + `,"roles":{"":"read"}}`,
			want: []Problem{{Path: "roles.", Code: CodeRequired}}},
		{name: "a role name over 100 characters", put: titleFields + `,"roles":{"` + role + `":"read"}}`,
			want: []Problem{{Path: "roles." + role, Code: CodeMax, Params: map[string]any{"max": 100}}}},
		{name: "two role names equal whatever the case", put: titleFields + `,"roles":{"Editor":"read","editor":"write"}}`,
			want: []Problem{{Path: "roles.editor", Code: CodeDuplicate}}},
		{name: "the administrator role", adminRole: "admin", put: titleFields + `,"roles":{"admin":"write"}}`,
			want: []Problem{{Path: "roles.admin", Code: CodeReadOnly}}},
		{name: "the administrator role whatever the case", adminRole: "admin", put: titleFields + `,"roles":{"ADMIN":"read"}}`,
			want: []Problem{{Path: "roles.ADMIN", Code: CodeReadOnly}}},
		{name: "a right other than read or write", put: titleFields + `,"roles":{"editor":"own"}}`,
			want: []Problem{{Path: "roles.editor", Code: CodeValues, Params: map[string]any{"values": []Right{RightRead, RightWrite}}}}},
		{name: "no fields", put: `{}`, want: []Problem{{Path: "fields", Code: CodeRequired}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			table := c.table
			if table == "" {
				table = "tags"
			}
			tables := c.tables
			if tables == nil {
				tables = setupItemsColumns()
			}
			in := setupInstance(t, tables)
			in.Components = c.components
			in.AdminRole = c.adminRole
			m, problems, err := Generate(in, Change{Table: table, Put: setupDefinition(t, c.put)})
			require.NoError(t, err)
			assert.Nil(t, m)
			assert.ElementsMatch(t, c.want, problems)
		})
	}
}

func Test_Generate_ProblemsTogether(t *testing.T) {
	in := setupInstance(t, setupItemsColumns())
	put := `{"fields":[{"name":"Bad","type":"text"},{"name":"title","type":"text"},{"name":"title","type":"text"},` +
		`{"name":"owner","type":"relation"}],"indexes":[{"fields":[]}]}`
	m, problems, err := Generate(in, Change{Table: "1bad", Put: setupDefinition(t, put)})
	require.NoError(t, err)
	assert.Nil(t, m)
	assert.ElementsMatch(t, []Problem{
		{Path: "name", Code: CodePattern, Params: namePattern},
		{Path: "fields.Bad", Code: CodePattern, Params: namePattern},
		{Path: "fields.title", Code: CodeDuplicate},
		{Path: "fields.owner.table", Code: CodeRequired},
		{Path: "indexes.0", Code: CodeRequired},
	}, problems)
}
