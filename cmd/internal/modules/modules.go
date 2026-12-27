// Package modules lists the modules Amer hosts, once for its binaries.
package modules

import (
	"github.com/MyAppLibs/go-pkg/starter"

	"github.com/amauryval/amer/internal/amer"
)

// RegisterFlags declares the flags of every module, in the order the starter opens them, before
// flag.Parse.
func RegisterFlags() []starter.ModuleFlags {
	return []starter.ModuleFlags{amer.RegisterFlags()}
}
