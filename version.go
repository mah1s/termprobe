package main

import "runtime/debug"

// version is set by the Makefile and by release builds, from the git tag
var version string

// programVersion returns the version of this build.
// Builds without the Makefile, such as go install, use the version recorded by Go, if any.
func programVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
