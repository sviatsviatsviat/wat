package common

// Installation is what a Doctor compares its agent's hook config file with.
type Installation struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the wat executable that installed commands should name.
	WatPath string
	// Hooks are the enabled hooks; the events they target need one entry each.
	Hooks    []Hook
	ReadFile func(string) ([]byte, error)
}
