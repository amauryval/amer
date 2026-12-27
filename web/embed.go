// Package web serves the built frontend embedded in the binary: whatever is built into dist.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Assets returns the built frontend, rooted at the directory index.html sits in.
func Assets() (fs.FS, error) {
	return fs.Sub(dist, "dist")
}
