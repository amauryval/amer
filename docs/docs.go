// Package docs embeds the application's documentation: the API description swag writes from the
// routes' comments (ADR-0006) and the hand-drawn architecture map kept with the code (ADR-0007). The
// package views generated from the imports, packages.md, are checked by this package's tests and
// read in the repository, never served.
package docs

import (
	_ "embed"

	"github.com/MyAppLibs/go-pkg/starter"
)

//go:embed swagger.json
var api []byte

//go:embed architecture.md
var architecture []byte

// Docs returns the API description and the architecture map, as the starter serves them.
func Docs() starter.Docs {
	return starter.Docs{API: api, Architecture: architecture}
}
