package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_Function(t *testing.T) {
	const openText = `{"functions":{"contact":{"public":true}},"tables":{}}`
	const closeText = `{"functions":{"contact":{"public":false}},"tables":{}}`
	cases := []struct {
		name         string
		publicFns    map[string]bool
		function     string
		public       bool
		wantText     string
		wantProblems []Problem
	}{
		{name: "a function is opened", function: "contact", public: true, wantText: openText},
		{name: "a function is closed", publicFns: map[string]bool{"contact": true}, function: "contact",
			wantText: closeText},
		{name: "an open function opened again writes nothing", publicFns: map[string]bool{"contact": true},
			function: "contact", public: true},
		{name: "a closed function closed again writes nothing", function: "contact"},
		{name: "a name that is not a function name is refused", function: "Contact", public: true,
			wantProblems: []Problem{{Path: "name", Code: CodePattern,
				Params: map[string]any{"pattern": `^[a-z][a-z0-9_-]*$`}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())
			in.PublicFunctions = c.publicFns
			m, problems, err := Generate(in, Change{Function: c.function, Public: c.public})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Nil(t, m)
				assert.Equal(t, c.wantProblems, problems)
				return
			}
			require.NotNil(t, m)
			assert.Empty(t, problems)
			assert.Equal(t, c.wantText, textOf(t, m))
		})
	}
}
