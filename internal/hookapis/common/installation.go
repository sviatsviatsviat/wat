package common

// Installation is what a Doctor compares its agent's hook config file with.
type Installation struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
	// WatPath is the wat executable that installed commands should name.
	WatPath string
	// Hooks are the enabled hooks. Each event they target, once the Doctor's
	// PortableAdapter adapts them, needs one entry.
	Hooks    []Hook
	ReadFile func(string) ([]byte, error)
}
