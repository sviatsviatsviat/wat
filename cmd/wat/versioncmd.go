package main

type versionCmd struct{}

func (versionCmd) Run() error {
	return status(runVersion())
}

// versionHelp is what "wat version --help" prints below the summary.
const versionHelp = `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`

func (versionCmd) Help() string { return versionHelp }
