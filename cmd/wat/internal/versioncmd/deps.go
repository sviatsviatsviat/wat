package versioncmd

import "io"

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// Stdout receives the version.
	Stdout io.Writer
}
