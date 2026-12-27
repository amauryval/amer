package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Was(t *testing.T) {
	const listsBlock = `{"tables":{"items":{"fields":{"tags":{"type":"relations","table":"parents"}}}}}`
	cases := []struct {
		name           string
		edits          []func(*Definition)
		wantStatements []string
		wantLost       []string
		wantRenames    []ListRename
		wantContains   []string
	}{
		{name: "a list renamed keeps its link table: no statement, its was in the block",
			edits:        []func(*Definition){editField("tags", func(f *FieldDefinition) { f.Name, f.Was = "labels", "tags" })},
			wantRenames:  []ListRename{{Table: "items", Was: "tags", Name: "labels"}},
			wantContains: []string{`"was": "tags"`}},
		{name: "a relation made a list drops its column, its former name in was",
			edits:          []func(*Definition){editField("parent_id", func(f *FieldDefinition) { f.Type = Relations })},
			wantStatements: []string{`ALTER TABLE "items" DROP COLUMN "parent_id"`},
			wantLost:       []string{"parent_id"},
			wantRenames:    []ListRename{{Table: "items", Was: "parent_id", Name: "parent_id"}},
			wantContains:   []string{`"was": "parent_id"`}},
		{name: "a list made a relation adds its column filled from the first element",
			edits: []func(*Definition){editField("tags", func(f *FieldDefinition) { f.Type = Relation })},
			wantStatements: []string{
				`ALTER TABLE "items" ADD COLUMN "tags" TEXT REFERENCES "parents"(id)`,
				`UPDATE "items" SET "tags" = (SELECT target FROM "_rel_items_tags" WHERE record = "items".id ORDER BY position LIMIT 1)`,
			},
			wantLost:     []string{"tags"},
			wantContains: []string{`"fields": null`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns(), listsBlock)
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			assert.Equal(t, c.wantStatements, statementsOf(m.Text))
			assert.ElementsMatch(t, c.wantLost, keysOf(m.Lost))
			assert.Equal(t, c.wantRenames, setupBlock(t, m.Text).ListRenames())
			for _, text := range c.wantContains {
				assert.Contains(t, m.Text, text)
			}
		})
	}
}
