package common

// InstalledCommand is a command handler of a hook config file.
type InstalledCommand struct {
	// Event is the native event the handler is listed under.
	Event string
	// Command is the handler's shell command.
	Command string
}
