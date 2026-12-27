package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tagsCreateText = `CREATE TABLE "tags" (
  _rowid INTEGER PRIMARY KEY,
  id TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  _version INTEGER NOT NULL,
  "title" TEXT,
  "count" INTEGER NOT NULL DEFAULT 5
);
`

func Test_Generate_CreateText(t *testing.T) {
	cases := []struct {
		name     string
		put      string
		wantText string
	}{
		{name: "a new table with a default and api writes its statement then its block",
			put: `{"fields":[{"name":"title","type":"text"},{"name":"count","type":"integer","required":true,"default":5}],"api":true}`,
			wantText: tagsCreateText + "\n" + `/* amer
{
  "tables": {
    "tags": {
      "api": true
    }
  }
}
*/
`},
		{name: "a new table of inferred types writes its statement alone",
			put: `{"fields":[{"name":"title","type":"text"}]}`,
			wantText: `CREATE TABLE "tags" (
  _rowid INTEGER PRIMARY KEY,
  id TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  _version INTEGER NOT NULL,
  "title" TEXT
);
`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())
			m, problems, err := Generate(in, Change{Table: "tags", Put: setupDefinition(t, c.put)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			assert.Equal(t, "create_tags", m.Title)
			assert.Equal(t, c.wantText, m.Text)
			assert.Empty(t, m.Lost)
			assert.Empty(t, m.Checks)
		})
	}
}

func Test_Generate_CreateIndexes(t *testing.T) {
	cases := []struct {
		name        string
		put         string
		taken       []string
		wantIndexes []string
	}{
		{name: "a unique field gets a unique key named after it",
			put:         `{"fields":[{"name":"title","type":"text","unique":true}]}`,
			wantIndexes: []string{`CREATE UNIQUE INDEX "tags_title_key" ON "tags" ("title")`}},
		{name: "a declared index gets an _idx name over its columns",
			put:         `{"fields":[{"name":"title","type":"text"},{"name":"count","type":"integer"}],"indexes":[{"fields":["title","count"]}]}`,
			wantIndexes: []string{`CREATE INDEX "tags_title_count_idx" ON "tags" ("title", "count")`}},
		{name: "a declared unique over several fields gets a unique key",
			put: `{"fields":[{"name":"title","type":"text"},{"name":"count","type":"integer"}],` +
				`"indexes":[{"fields":["title","count"],"unique":true}]}`,
			wantIndexes: []string{`CREATE UNIQUE INDEX "tags_title_count_key" ON "tags" ("title", "count")`}},
		{name: "a taken name gets _2",
			put:         `{"fields":[{"name":"title","type":"text","unique":true}]}`,
			taken:       []string{"tags_title_key"},
			wantIndexes: []string{`CREATE UNIQUE INDEX "tags_title_key_2" ON "tags" ("title")`}},
		{name: "a name taken with its _2 gets _3",
			put:         `{"fields":[{"name":"title","type":"text","unique":true}]}`,
			taken:       []string{"tags_title_key", "tags_title_key_2"},
			wantIndexes: []string{`CREATE UNIQUE INDEX "tags_title_key_3" ON "tags" ("title")`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())
			in = setupEdit(in, "parents", func(e *Existing) {
				for _, name := range c.taken {
					e.Indexes = append(e.Indexes, Index{Name: name})
				}
			})
			m, problems, err := Generate(in, Change{Table: "tags", Put: setupDefinition(t, c.put)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			statements := statementsOf(m.Text)
			require.NotEmpty(t, statements)
			assert.Equal(t, c.wantIndexes, statements[1:])
		})
	}
}
