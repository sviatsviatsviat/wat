package installcmd

import (
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// GetInstallers resolves the agent name, or returns all installers in order
	// for an empty name.
	GetInstallers func(string) []common.Installer
	// Root is the absolute path of the directory wat runs in.
	Root string
	// Hooks are the enabled hooks, whose events are installed. Nil holds none.
	Hooks []common.Hook
	// Stderr receives errors.
	Stderr    io.Writer
	Stat      func(string) (os.FileInfo, error)
	ReadFile  func(string) ([]byte, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
	LookPath  func(string) (string, error)
}
