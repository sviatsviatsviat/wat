package config

import "os"

// Ext is the suffix of a module's config file.
const Ext = ".toml"

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{ReadDir: os.ReadDir, ReadFile: os.ReadFile}
}
