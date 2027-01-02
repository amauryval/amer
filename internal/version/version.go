// Package version holds the build identity of the binary, set by -ldflags.
package version

// The build identity, "dev" and "unknown" outside a build that sets it.
var (
	Version   = "v0.2.2"
	Commit    = "a1f1eab"
	BuildDate = "2027-01-02"
)
