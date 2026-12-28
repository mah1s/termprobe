package main

import "testing"

func TestProgramVersion(t *testing.T) {
	defer func(original string) { version = original }(version)

	version = "v1.2.3"
	if got := programVersion(); got != "v1.2.3" {
		t.Errorf("got %q, want the version set by the build", got)
	}

	version = ""
	if got := programVersion(); got == "" || got == "(devel)" {
		t.Errorf("got %q, want a usable fallback", got)
	}
}
