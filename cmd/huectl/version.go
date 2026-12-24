package main

import "runtime/debug"

// version is set at release time with -ldflags "-X main.version=...".
var version string

// resolveVersion returns the release version, falling back to the module
// version recorded by "go install ...@vX.Y.Z", or "dev" for local builds.
func resolveVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}
