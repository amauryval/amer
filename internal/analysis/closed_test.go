package analysis

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/duck"
)

func Test_Analyzer_Analyze_Unreachable(t *testing.T) {
	cases := []struct {
		name  string
		named bool
		query func(kept, other string) string
	}{
		{
			name: "read_csv of another content",
			query: func(_, other string) string {
				return "SELECT * FROM read_csv(" + duck.Literal(other) + ")"
			},
		},
		{
			name:  "read_text of the content named itself",
			named: true,
			query: func(kept, _ string) string {
				return "SELECT content FROM read_text(" + duck.Literal(kept) + ")"
			},
		},
		{
			name: "read_text of /etc/hostname",
			query: func(string, string) string {
				return "SELECT content FROM read_text('/etc/hostname')"
			},
		},
		{
			name: "glob",
			query: func(string, string) string {
				return "SELECT * FROM glob('/*')"
			},
		},
		{
			name: "ATTACH",
			query: func(_, other string) string {
				return "ATTACH " + duck.Literal(other) + " AS other_db"
			},
		},
		{
			name: "COPY TO a path in the contents",
			query: func(kept, _ string) string {
				return "COPY (SELECT 1 AS n) TO " + duck.Literal(kept) + " (FORMAT csv)"
			},
		},
		{
			name: "SET",
			query: func(string, string) string {
				return "SET enable_external_access = true"
			},
		},
		{
			name: "INSTALL",
			query: func(string, string) string {
				return "INSTALL spatial"
			},
		},
		{
			name: "LOAD",
			query: func(string, string) string {
				return "LOAD spatial"
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			keptID := setupFile(t, r, "kept.csv", []byte("n\n1\n"))
			otherID := setupFile(t, r, "other.csv", []byte("n\n2\n"))
			kept, other := setupPath(t, r, keptID), setupPath(t, r, otherID)
			asked := Analysis{Query: c.query(kept, other)}
			if c.named {
				asked.Sources = map[string]Source{"items": DataFile(keptID)}
			}
			assert.ErrorIs(t, r.analyzer.Analyze(t.Context(), asked, setupDiscard), ErrQuestion)
			content, err := os.ReadFile(kept)
			require.NoError(t, err)
			assert.Equal(t, "n\n1\n", string(content))
		})
	}
}
