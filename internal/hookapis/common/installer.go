package common

import (
	"os"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Installer replaces an agent's managed hook entries with the events targeted
// by the enabled hooks. It creates a missing config only when an event needs an
// entry.
type Installer func(InstallCall) error

// InstallCall holds the desired installation and the file operations used to
// apply it.
type InstallCall struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the executable that installed commands should name.
	WatPath string
	// GetHooks returns the enabled hooks of an agent.
	GetHooks         func(agent string) []hooks.Hook
	ParseHookCommand HookCommandParser
	ReadFile         func(string) ([]byte, error)
	Stat             func(string) (os.FileInfo, error)
	MkdirAll         func(string, os.FileMode) error
	WriteFile        func(string, []byte, os.FileMode) error
}
