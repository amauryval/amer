package docs

import (
	"errors"
	"flag"
	"fmt"
	"go/build"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite packages.md from the code")

const (
	modulePath = "github.com/amauryval/amer/"
	rootNode   = "amer"
	root       = ".."
)

var codePath = regexp.MustCompile(`(?:internal|cmd|web|docs|modules)/[A-Za-z0-9_./-]*[A-Za-z0-9_-]`)

type graph map[string]map[string]bool

func (g graph) add(node, target string, static bool) {
	if g[node] == nil {
		g[node] = map[string]bool{}
	}
	if target != "" {
		g[node][target] = g[node][target] || static
	}
}

func setupGoGraph(t *testing.T) graph {
	t.Helper()
	g := graph{}
	addPackage(g, rootNode, root)
	for _, top := range []string{"cmd", "internal", "web", "modules"} {
		start := filepath.Join(root, top)
		if _, err := os.Stat(start); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		require.NoError(t, filepath.WalkDir(start, func(dir string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return err
			}
			if d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			addPackage(g, filepath.ToSlash(strings.TrimPrefix(dir, root+string(filepath.Separator))), dir)

			return nil
		}))
	}

	return g
}

func addPackage(g graph, node, dir string) {
	pkg, err := build.ImportDir(dir, 0)
	if err != nil {
		return
	}
	g.add(node, "", true)
	for _, imported := range pkg.Imports {
		if own, ok := ownNode(imported); ok {
			g.add(node, own, true)
		}
	}
}

func ownNode(imported string) (string, bool) {
	if imported == strings.TrimSuffix(modulePath, "/") {
		return rootNode, true
	}
	return strings.CutPrefix(imported, modulePath)
}

func layer(node string) string {
	switch {
	case node == rootNode:
		return "root"
	case strings.HasPrefix(node, "cmd/"), node == "web":
		return "bin"
	default:
		return "module"
	}
}

func nodeID(node string) string {
	return "n_" + strings.NewReplacer("/", "_", "-", "_", ".", "_").Replace(node)
}

func diagram(g graph) string {
	var nodes, edges []string
	seen := map[string]bool{}
	add := func(node string) {
		if !seen[node] {
			seen[node] = true
			nodes = append(nodes, fmt.Sprintf("  %s[\"%s\"]:::%s", nodeID(node), node, layer(node)))
		}
	}
	sources := slices.Sorted(maps.Keys(g))
	for _, source := range sources {
		add(source)
		targets := make([]string, 0, len(g[source]))
		for target := range g[source] {
			targets = append(targets, target)
		}
		slices.Sort(targets)
		for _, target := range targets {
			add(target)
			arrow := "-.->"
			if g[source][target] {
				arrow = "-->"
			}
			edges = append(edges, fmt.Sprintf("  %s %s %s", nodeID(source), arrow, nodeID(target)))
		}
	}
	slices.Sort(nodes)

	return strings.Join(append(append([]string{
		"flowchart TB",
		"  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130",
		"  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130",
		"  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130",
	}, nodes...), edges...), "\n")
}

func render(goGraph graph) string {
	return fmt.Sprintf("\n# Paquets Go\n\nLes paquets et ce qu'ils importent les uns des autres. Vue générée depuis les imports du code.\n\n```mermaid\n%s\n```\n", diagram(goGraph))
}

func Test_PackagesMap(t *testing.T) {
	want := render(setupGoGraph(t))
	if *update {
		require.NoError(t, os.WriteFile("packages.md", []byte(want), 0o644))
	}
	got, err := os.ReadFile("packages.md")
	require.NoError(t, err)

	assert.Equal(t, want, string(got), "packages.md is stale: run mise run generate-architecture")
}

func Test_ArchitecturePaths(t *testing.T) {
	content, err := os.ReadFile("architecture.md")
	require.NoError(t, err)
	cases := codePath.FindAllString(string(content), -1)
	slices.Sort(cases)
	for _, cited := range slices.Compact(cases) {
		t.Run(cited, func(t *testing.T) {
			_, err := os.Stat(filepath.Join(root, cited))
			assert.NoError(t, err, "architecture.md names %s, which does not exist", cited)
		})
	}
}

func (g graph) twoWay() [][2]string {
	var pairs [][2]string
	for node, targets := range g {
		for target := range targets {
			if _, back := g[target][node]; back && node < target {
				pairs = append(pairs, [2]string{node, target})
			}
		}
	}
	slices.SortFunc(pairs, func(a, b [2]string) int { return strings.Compare(a[0]+" "+a[1], b[0]+" "+b[1]) })

	return pairs
}

func Test_graph_twoWay(t *testing.T) {
	g := graph{}
	g.add("a", "b", true)
	g.add("b", "a", false)
	g.add("b", "c", true)

	assert.Equal(t, [][2]string{{"a", "b"}}, g.twoWay())
}

func Test_PackagesOneWay(t *testing.T) {
	assert.Empty(t, setupGoGraph(t).twoWay(), "two Go packages import each other's directories")
}

func moduleOf(node string) string {
	parts := strings.SplitN(node, "/", 3)
	if len(parts) < 2 {
		return node
	}

	return parts[0] + "/" + parts[1]
}

func Test_Layers(t *testing.T) {
	cases := []struct {
		name      string
		imports   func(node string) bool
		forbidden func(node, target string) bool
	}{
		{
			name:      "no package under internal imports the root package or a module",
			imports:   func(node string) bool { return strings.HasPrefix(node, "internal/") },
			forbidden: func(_, target string) bool { return target == rootNode || strings.HasPrefix(target, "modules/") },
		},
		{
			name:      "internal/store imports internal/schema and internal/rules alone",
			imports:   func(node string) bool { return node == "internal/store" },
			forbidden: func(_, target string) bool { return target != "internal/schema" && target != "internal/rules" },
		},
		{
			name:      "internal/rules imports internal/schema alone",
			imports:   func(node string) bool { return node == "internal/rules" },
			forbidden: func(_, target string) bool { return target != "internal/schema" },
		},
		{
			name:      "internal/schema imports no package of Amer",
			imports:   func(node string) bool { return node == "internal/schema" },
			forbidden: func(_, _ string) bool { return true },
		},
		{
			name:    "no module imports another module",
			imports: func(node string) bool { return strings.HasPrefix(node, "modules/") },
			forbidden: func(node, target string) bool {
				return strings.HasPrefix(target, "modules/") && moduleOf(target) != moduleOf(node)
			},
		},
	}
	goGraph := setupGoGraph(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var violations []string
			for node, targets := range goGraph {
				for target := range targets {
					if c.imports(node) && c.forbidden(node, target) {
						violations = append(violations, node+" -> "+target)
					}
				}
			}
			slices.Sort(violations)

			assert.Empty(t, violations)
		})
	}
}
