package workspaceopen

// PluginPaths returns a workspaceOpen result that loads the given absolute
// plugin directories for the current workspace.
func PluginPaths(paths []string) Output {
	return workspaceFields{pluginPaths: append([]string(nil), paths...)}.response()
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}
