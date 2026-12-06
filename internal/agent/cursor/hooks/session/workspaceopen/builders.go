package workspaceopen

// PluginPaths returns a workspaceOpen result that loads the given absolute
// plugin directories for the current workspace.
func PluginPaths(paths []string) Output {
	return results{}.PluginPaths(paths)
}
