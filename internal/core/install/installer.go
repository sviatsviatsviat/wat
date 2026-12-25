package install

import (
	"os"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Installer removes the wat hook entries that releases up to v0.10.0 wrote into
// an agent's config and keeps the rest. It never creates a config.
type Installer func(Call) error

// Call holds the file operations an Installer uses and the program that decides
// which entries are managed.
type Call struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the executable that managed commands name.
	WatPath          string
	ParseHookCommand hooks.HookCommandParser
	ReadFile         func(string) ([]byte, error)
	Stat             func(string) (os.FileInfo, error)
	WriteFile        func(string, []byte, os.FileMode) error
}
