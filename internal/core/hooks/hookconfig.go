package hooks

// HookConfig is the format of one agent's hook config file.
type HookConfig struct {
	// Path is the file, slash-separated and relative to the repository root.
	Path string
	// Commands returns the command handlers of file, in no particular order,
	// as the agent runs them: Claude Code's "cd $CLAUDE_PROJECT_DIR && "
	// prefix is dropped.
	Commands func(file JSONObject) ([]InstalledCommand, error)
	// Reconcile removes the handlers whose command managed accepts. Everything
	// else in file is kept.
	Reconcile func(file *JSONObject, managed func(command string) bool) error
}
