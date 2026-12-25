package doctor

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// Installation is what a Doctor reads its agent's hook config file with.
type Installation struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the wat executable that managed commands name.
	WatPath          string
	ReadFile         func(string) ([]byte, error)
	ParseHookCommand hooks.HookCommandParser
}
