package initcmd

import (
	"io"
	"os"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// EncodeConfig returns .wat.json with every module's effective settings.
	EncodeConfig func() ([]byte, error)
	// Stdout receives what was written.
	Stdout io.Writer
	// Stderr receives errors.
	Stderr io.Writer
	// Stat reports on a path, as os.Stat does.
	Stat func(string) (os.FileInfo, error)
	// WriteFile writes a file, as os.WriteFile does.
	WriteFile func(string, []byte, os.FileMode) error
}
