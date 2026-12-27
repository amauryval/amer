// Package version holds the build identity of the binary, set by -ldflags.
package version

// The build identity, "dev" and "unknown" outside a build that sets it.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)
