// Package version holds the build identity of the binary, set by -ldflags.
package version

// The build identity, "dev" and "unknown" outside a build that sets it.
var (
	Version   = "v0.2.1"
	Commit    = "a24247a"
	BuildDate = "2027-01-02"
)
