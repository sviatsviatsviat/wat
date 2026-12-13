package initcmd

import (
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// Project holds the settings to write.
	Project shared.Project
	// Stdout receives what was written.
	Stdout io.Writer
	// Stderr receives errors.
	Stderr io.Writer
	// Stat reports on a path, as os.Stat does.
	Stat func(string) (os.FileInfo, error)
	// WriteFile writes a file, as os.WriteFile does.
	WriteFile func(string, []byte, os.FileMode) error
}
