package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Drop(t *testing.T) {
	cases := []struct {
		name       string
		table      string
		components []string
		wantText   string
		wantErr    bool
	}{
		{name: "a table is dropped", table: "items", wantText: "DROP TABLE \"items\";\n"},
		{name: "the table of a component is refused, its component alone drops it", table: "shop_orders",
			components: []string{"shop"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := setupItemsColumns()
			columns["shop_orders"] = []Column{{Name: "total", Declared: "INTEGER"}}
			in := setupInstance(t, columns)
			in.Components = c.components
			m, problems, err := Generate(in, Change{Table: c.table, Drop: true})
			if c.wantErr {
				var componentErr *ComponentTableError
				require.ErrorAs(t, err, &componentErr)
				assert.Equal(t, c.table, componentErr.Table)
				assert.Nil(t, m)
				return
			}
			require.NoError(t, err)
			assert.Empty(t, problems)
			require.NotNil(t, m)
			assert.Equal(t, "drop_"+c.table, m.Title)
			assert.Equal(t, c.wantText, m.Text)
			assert.Equal(t, []string{c.table}, keysOf(m.Lost))
		})
	}
}
