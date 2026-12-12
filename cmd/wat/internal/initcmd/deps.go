package initcmd

import (
	"os"
)

// Deps holds the injectable file system dependencies of Cmd.
type Deps struct {
	// Stat reports on a path, as os.Stat does.
	Stat func(string) (os.FileInfo, error)
	// WriteFile writes a file, as os.WriteFile does.
	WriteFile func(string, []byte, os.FileMode) error
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{Stat: os.Stat, WriteFile: os.WriteFile}
}
