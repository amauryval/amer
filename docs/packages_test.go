package docs

import (
	"flag"
	"fmt"
	"go/build"
	"io/fs"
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
	modulePath   = "github.com/amauryval/amer/"
	platformPath = "github.com/MyAppLibs/go-pkg/"
	root         = ".."
)

// goPlatform prefixes the node of a package of the platform's Go module, which the map shows as a
// target of the application's imports, never with its own imports.
const goPlatform = "go-pkg/"

var codePath = regexp.MustCompile(`(?:internal|cmd|web|docs)/[A-Za-z0-9_./-]*[A-Za-z0-9_-]`)

type graph map[string]map[string]bool

func (g graph) add(node, target string, static bool) {
	if g[node] == nil {
		g[node] = map[string]bool{}
	}
	if target != "" {
		g[node][target] = g[node][target] || static
	}
}

type section struct {
	title, intro string
	owns         func(node string) bool
}

func setupGoGraph(t *testing.T) graph {
	t.Helper()
	g := graph{}
	for _, top := range []string{"cmd", "internal", "docs"} {
		require.NoError(t, filepath.WalkDir(filepath.Join(root, top), func(dir string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return err
			}
			pkg, err := build.ImportDir(dir, 0)
			if err != nil {
				return nil
			}
			node := filepath.ToSlash(strings.TrimPrefix(dir, root+string(filepath.Separator)))
			g.add(node, "", true)
			for _, imported := range pkg.Imports {
				if own, ok := strings.CutPrefix(imported, modulePath); ok {
					g.add(node, own, true)
				} else if platform, ok := strings.CutPrefix(imported, platformPath); ok {
					g.add(node, goPlatform+platform, true)
				}
			}

			return nil
		}))
	}

	return g
}

func layer(node string) string {
	switch {
	case strings.HasPrefix(node, goPlatform):
		return "platform"
	case strings.HasPrefix(node, "cmd/"), node == "docs", node == "web":
		return "bin"
	default:
		return "module"
	}
}

func nodeID(node string) string {
	return "n_" + strings.NewReplacer("/", "_", "-", "_", ".", "_").Replace(node)
}

func diagram(g graph, s section) string {
	var nodes, edges []string
	seen := map[string]bool{}
	add := func(node string) {
		if !seen[node] {
			seen[node] = true
			nodes = append(nodes, fmt.Sprintf("  %s[\"%s\"]:::%s", nodeID(node), node, layer(node)))
		}
	}
	sources := make([]string, 0, len(g))
	for node := range g {
		if s.owns(node) {
			sources = append(sources, node)
		}
	}
	slices.Sort(sources)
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
		"  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130",
		"  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130",
		"  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130",
	}, nodes...), edges...), "\n")
}

func modulesOf(g graph, prefix string) []string {
	var names []string
	for node := range g {
		if rest, ok := strings.CutPrefix(node, prefix); ok {
			names = append(names, strings.Split(rest, "/")[0])
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
}

func sections(goGraph graph) []struct {
	g graph
	s section
} {
	under := func(prefix string) func(string) bool {
		return func(node string) bool {
			return node == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(node, prefix)
		}
	}
	out := []struct {
		g graph
		s section
	}{
		{goGraph, section{title: "Paquets Go : binaires", intro: "Les binaires de `cmd/` et le paquet `docs`, et ce qu'ils importent.", owns: func(n string) bool { return layer(n) == "bin" }}},
	}
	for _, name := range modulesOf(goGraph, "internal/") {
		out = append(out, struct {
			g graph
			s section
		}{goGraph, section{title: "Paquets Go : module " + name, intro: fmt.Sprintf("Les paquets de `internal/%s` et ce qu'ils importent, de leur module ou de la plateforme (`go-pkg`) ; jamais d'un autre module.", name), owns: under("internal/" + name + "/")}})
	}

	return out
}

func render(goGraph graph) string {
	var b strings.Builder
	for _, entry := range sections(goGraph) {
		fmt.Fprintf(&b, "\n# %s\n\n%s Vue générée depuis les imports du code.\n\n```mermaid\n%s\n```\n", entry.s.title, entry.s.intro, diagram(entry.g, entry.s))
	}

	return b.String()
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
