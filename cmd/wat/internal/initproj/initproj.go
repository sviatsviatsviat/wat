package initproj

import (
	"os"
)

// Deps holds injectable file system dependencies for Init.
type Deps struct {
	// Stat reports on a path, as os.Stat does.
	Stat func(string) (os.FileInfo, error)
	// MkdirAll creates a directory and its parents, as os.MkdirAll does.
	MkdirAll func(string, os.FileMode) error
	// WriteFile writes a file, as os.WriteFile does.
	WriteFile func(string, []byte, os.FileMode) error
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{Stat: os.Stat, MkdirAll: os.MkdirAll, WriteFile: os.WriteFile}
}
