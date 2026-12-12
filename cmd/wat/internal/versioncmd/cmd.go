package versioncmd

import (
	"fmt"
	"io"
	"runtime/debug"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

// Cmd is the wat version command. New builds one.
type Cmd struct {
	stdout io.Writer
	stderr io.Writer
}

// New returns the command that prints the version of this build.
func New(stdout, stderr io.Writer) Cmd {
	return Cmd{stdout: stdout, stderr: stderr}
}

// Run prints the version. It returns nil, or a shared.Status of 3 when the
// build has none.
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
		_, _ = fmt.Fprintln(c.stderr, "wat version: determine wat module version (build with -buildvcs=true or use a tagged build)")
		return shared.Status(shared.ExitRuntimeFailure)
	}
	_, _ = fmt.Fprintln(c.stdout, version)
	return nil
}

const help = `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`

// Help returns the long help of wat version, which Kong prints.
func (Cmd) Help() string { return help }
