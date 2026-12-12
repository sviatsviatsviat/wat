package main

import (
	"fmt"
	"io"
	"runtime/debug"
)

type versionCmd struct {
	stdout io.Writer
	stderr io.Writer
}

func (c versionCmd) Run() error {
	var version string
	if info, ok := debug.ReadBuildInfo(); ok {
		version = info.Main.Version
	}
	return status(runVersion(version, c.stdout, c.stderr))
}

const versionHelp = `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`

func (versionCmd) Help() string { return versionHelp }

func runVersion(version string, stdout, stderr io.Writer) int {
	// A build without VCS information reports "(devel)" as its version.
	if version == "" || version == "(devel)" {
		_, _ = fmt.Fprintln(stderr, "wat version: determine wat module version (build with -buildvcs=true or use a tagged build)")
		return exitRuntimeFailure
	}
	_, _ = fmt.Fprintln(stdout, version)
	return exitOK
}
