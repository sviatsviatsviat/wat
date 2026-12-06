package doctor

import (
	"io"
	"os"
	"os/exec"
)

// Deps holds injectable dependencies for doctor checks.
type Deps struct {
	Getenv     func(string) string
	LookupEnv  func(string) (string, bool)
	Getwd      func() (string, error)
	Stat       func(string) (os.FileInfo, error)
	ReadDir    func(string) ([]os.DirEntry, error)
	ReadFile   func(string) ([]byte, error)
	LookPath   func(string) (string, error)
	IsTerminal func(io.Writer) bool
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{
		Getenv:    os.Getenv,
		LookupEnv: os.LookupEnv,
		Getwd:     os.Getwd,
		Stat:      os.Stat,
		ReadDir:   os.ReadDir,
		ReadFile:  os.ReadFile,
		LookPath:  exec.LookPath,
		IsTerminal: func(w io.Writer) bool {
			f, ok := w.(*os.File)
			if !ok {
				return false
			}
			info, err := f.Stat()
			return err == nil && info.Mode()&os.ModeCharDevice != 0
		},
	}
}
