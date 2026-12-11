package config

import "os"

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{ReadFile: os.ReadFile}
}
