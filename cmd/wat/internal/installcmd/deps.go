package installcmd

import (
	"os"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/install"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// GetInstallers reports whether the name resolved. An empty name resolves
	// to all installers in order, even when none are registered.
	GetInstallers func(string) ([]install.Installer, bool)
	// Root is the absolute path of the directory wat runs in.
	Root string
	// GetHooks returns the enabled hooks of an agent, in invocation order.
	GetHooks  func(agent string) []hooks.Hook
	Stat      func(string) (os.FileInfo, error)
	ReadFile  func(string) ([]byte, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
	// Executable returns the path of the running wat, which installed
	// commands name unless --wat-path is given.
	Executable       func() (string, error)
	ParseHookCommand hooks.HookCommandParser
}
