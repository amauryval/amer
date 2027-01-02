// Package version holds the build identity of the binary, set by -ldflags.
package version

// The build identity, "dev" and "unknown" outside a build that sets it.
var (
	Version   = "v0.2.3"
	Commit    = "ec6ebb3"
	BuildDate = "2027-01-02"
)
