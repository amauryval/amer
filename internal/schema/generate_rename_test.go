package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Rename_Problems(t *testing.T) {
	cases := []struct {
		name     string
		to       string
		was      string
		wantPath string
		wantCode string
	}{
		{name: "an unknown former name", to: "things", was: "nope", wantPath: "was", wantCode: CodeUnknown},
		{name: "the name of another table, whatever its case", to: "PARENTS", was: "items", wantPath: "name", wantCode: CodeUnique},
		{name: "a name no table may take", to: "Things", was: "items", wantPath: "name", wantCode: CodePattern},
		{name: "a name of the engine", to: "_things", was: "items", wantPath: "name", wantCode: CodePattern},
		{name: "a name of a component", to: "shop_things", was: "items", wantPath: "name", wantCode: CodeReadOnly},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())
			in.Components = []string{"shop"}

			effect, problems, err := Generate(in, Change{Table: c.to, Put: &Definition{Was: c.was, Fields: []FieldDefinition{}}})

			require.NoError(t, err)
			assert.Nil(t, effect)
			var found []string
			for _, problem := range problems {
				found = append(found, problem.Path+" "+problem.Code)
			}
			assert.Contains(t, found, c.wantPath+" "+c.wantCode)
		})
	}
}

func Test_Generate_Rename_Component(t *testing.T) {
	columns := setupItemsColumns()
	columns["shop_orders"] = []Column{{Name: "total", Declared: "INTEGER"}}
	in := setupInstance(t, columns)
	in.Components = []string{"shop"}

	_, _, err := Generate(in, Change{Table: "orders", Put: &Definition{Was: "shop_orders", Fields: []FieldDefinition{}}})

	var componentErr *ComponentTableError
	require.ErrorAs(t, err, &componentErr)
	assert.Equal(t, "shop_orders", componentErr.Table)
}
