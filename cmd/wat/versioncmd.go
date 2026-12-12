package main

import "io"

type versionCmd struct {
	resolve func() string
	stdout  io.Writer
	stderr  io.Writer
}

func (c versionCmd) Run() error {
	return status(runVersion(c.resolve, c.stdout, c.stderr))
}

const versionHelp = `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`

func (versionCmd) Help() string { return versionHelp }
