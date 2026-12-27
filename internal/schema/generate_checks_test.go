package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type checkView struct {
	Path, Code string
	Probed     bool
	Min, Max   *float64
}

func viewOf(checks []Check) []checkView {
	var views []checkView
	for _, check := range checks {
		view := checkView{Path: check.Path, Code: check.Code}
		if check.Probe != nil {
			view.Probed, view.Min, view.Max = true, check.Probe.Min, check.Probe.Max
		}
		views = append(views, view)
	}
	return views
}

func Test_Generate_Checks(t *testing.T) {
	zero, ten, twenty := 0.0, 10.0, 20.0
	cases := []struct {
		name      string
		block     string
		edits     []func(*Definition)
		wantLost  []string
		wantViews []checkView
	}{
		{name: "a retyped field lists its values against the new bounds", wantLost: []string{"note"},
			edits: []func(*Definition){editField("note", func(f *FieldDefinition) {
				f.Type, f.Min, f.Max = Integer, &zero, &ten
			})},
			wantViews: []checkView{{Path: "fields.note", Probed: true, Min: &zero, Max: &ten}}},
		{name: "a field made required is checked for its nulls",
			edits:     []func(*Definition){editField("note", func(f *FieldDefinition) { f.Required = true })},
			wantViews: []checkView{{Path: "fields.note", Code: CodeRequired}}},
		{name: "a field made unique is checked for its duplicates",
			edits:     []func(*Definition){editField("note", func(f *FieldDefinition) { f.Unique = true })},
			wantViews: []checkView{{Path: "fields.note", Code: CodeUnique}}},
		{name: "a changed max alone is probed on the max", block: `{"tables":{"items":{"fields":{"count":{"type":"integer","min":0,"max":10}}}}}`,
			edits:     []func(*Definition){editField("count", func(f *FieldDefinition) { f.Max = &twenty })},
			wantViews: []checkView{{Path: "fields.count", Probed: true, Max: &twenty}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block := c.block
			if block == "" {
				block = `{}`
			}
			in := setupInstance(t, setupItemsColumns(), block)
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			assert.ElementsMatch(t, c.wantLost, keysOf(m.Lost))
			assert.ElementsMatch(t, c.wantViews, viewOf(m.Checks))
		})
	}
}
