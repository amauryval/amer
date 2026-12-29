package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_RenameAPI(t *testing.T) {
	apis := map[string][]Version{
		"shop": {{Name: "v1", VersionContent: VersionContent{On: true}}},
		"blog": {{Name: "v1", VersionContent: VersionContent{On: true}}},
	}
	cases := []struct {
		name         string
		to           string
		taken        bool
		wantProblems []string
		wantRename   *APIRename
	}{
		{name: "a name renamed to", to: "store", wantRename: &APIRename{From: "shop", To: "store"}},
		{name: "a name with a capital", to: "Store", wantProblems: []string{"name pattern"}},
		{name: "a reserved name", to: "api", wantProblems: []string{"name reserved"}},
		{name: "the name of another API", to: "blog", wantProblems: []string{"name duplicate"}},
		{name: "a name the project takes", to: "store", taken: true, wantProblems: []string{"name taken"}},
		{name: "its own name changes nothing", to: "shop"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			to := c.to
			effect, problems, err := Generate(Instance{APIs: apis},
				Change{API: &VersionChange{API: "shop", Rename: &to, Taken: c.taken}})
			require.NoError(t, err)
			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, setupProblemKeys(problems))
				return
			}
			require.NotNil(t, effect)
			assert.Equal(t, c.wantRename, effect.APIRename)
			assert.Equal(t, c.wantRename == nil, effect.Empty())
		})
	}
}
