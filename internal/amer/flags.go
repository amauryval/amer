package amer

import "github.com/MyAppLibs/go-pkg/starter"

// Flags are the module's flags: it has none.
type Flags struct{}

// RegisterFlags declares no flag; it gives the module's builder.
func RegisterFlags() *Flags {
	return &Flags{}
}

// Build returns the module; it refuses nothing.
func (f *Flags) Build(string) (starter.Module, error) {
	return New(), nil
}
