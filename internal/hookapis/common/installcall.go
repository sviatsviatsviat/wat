package common

import "os"

// InstallCall holds the desired installation and the file operations used to
// apply it.
type InstallCall struct {
	Installation
	Stat      func(string) (os.FileInfo, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
}
