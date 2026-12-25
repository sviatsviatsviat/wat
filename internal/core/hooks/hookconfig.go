package hooks

// HookConfig is the format of one agent's hook config file.
type HookConfig struct {
	// Path is the file, slash-separated and relative to the repository root.
	Path string
	// Commands returns the command handlers of file, in no particular order,
	// without what the agent's package adds around a wat hook command line.
	Commands func(file JSONObject) ([]InstalledCommand, error)
	// Reconcile removes the handlers whose command managed accepts, which
	// receives each command as Commands returns it. Everything else in file is
	// kept.
	Reconcile func(file *JSONObject, managed func(command string) bool) error
}
