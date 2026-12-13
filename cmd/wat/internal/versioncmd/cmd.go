package versioncmd

import (
	"errors"
	"fmt"
	"runtime/debug"
)

// Cmd is the wat version command. New builds one.
type Cmd struct {
	Deps `kong:"-"`
}

// New returns the command that prints the version of this build.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run prints the version and fails when the build has none.
func (c Cmd) Run() error {
	var version string
	if info, ok := debug.ReadBuildInfo(); ok {
		version = info.Main.Version
	}
	return c.report(version)
}

func (c Cmd) report(version string) error {
	// A build without VCS information reports "(devel)" as its version.
	if version == "" || version == "(devel)" {
		return errors.New("wat version: determine wat module version (build with -buildvcs=true or use a tagged build)")
	}
	_, _ = fmt.Fprintln(c.Stdout, version)
	return nil
}

const help = `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`

// Help returns the long help of wat version, which Kong prints.
func (Cmd) Help() string { return help }
