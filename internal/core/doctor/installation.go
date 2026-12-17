package doctor

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// Installation is what a Doctor compares its agent's hook config file with.
type Installation struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the wat executable that installed commands should name.
	WatPath string
	// Hooks are the enabled hooks of the Doctor's agent.
	Hooks            []hooks.Hook
	ReadFile         func(string) ([]byte, error)
	ParseHookCommand hooks.HookCommandParser
}
