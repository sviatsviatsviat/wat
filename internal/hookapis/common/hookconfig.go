package common

// HookConfig is the format of one agent's hook config file. Its commands are wat
// hook command lines: what it adds to them on writing, it strips on reading.
type HookConfig interface {
	// Path is the file, slash-separated and relative to the repository root.
	Path() string
	// Commands returns the command handlers of file, in no particular order.
	Commands(file JSONObject) ([]InstalledCommand, error)
	// Reconcile removes the handlers whose command managed accepts, then adds one
	// for each event of commands. Everything else in file is kept.
	Reconcile(file *JSONObject, managed func(command string) bool, commands map[string]string) error
	// Warnings lists the settings of file that keep hooks from running.
	Warnings(file JSONObject) []ConfigWarning
}
