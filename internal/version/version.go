// Package version holds the build identity of the binary, set by -ldflags.
package version

// The build identity, "dev" and "unknown" outside a build that sets it.
var (
	Version   = "v0.1.5"
	Commit    = "44bca7c"
	BuildDate = "2027-01-01"
)
