package common

import "os"

// InstallCall holds the desired installation and the file operations used to
// apply it.
type InstallCall struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the executable that installed commands should name.
	WatPath string
	// Hooks are the enabled hooks. Nil holds none.
	Hooks     []Hook
	ReadFile  func(string) ([]byte, error)
	Stat      func(string) (os.FileInfo, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
}
