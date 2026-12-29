package main

import "runtime/debug"

// version is set by release builds with -ldflags "-X main.version=v1.2.3".
var version = "dev"

// buildVersion returns the version to show. Release builds set version;
// `go install …@v1.2.3` does not, but records the module version in the
// binary, so it is read from there.
func buildVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return moduleVersion(info.Main.Version)
	}
	return version
}

// moduleVersion maps a module version to what is shown: "(devel)", or no
// version at all, means a local build.
func moduleVersion(v string) string {
	if v == "" || v == "(devel)" {
		return "dev"
	}
	return v
}
