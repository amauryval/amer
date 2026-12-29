// Package version holds the build identity of the binary, set by -ldflags.
package version

// The build identity, "dev" and "unknown" outside a build that sets it.
var (
	Version   = "v0.1.0-beta.1"
	Commit    = "e50bcc5"
	BuildDate = "2026-12-29"
)
