package filechanged

// WatchPaths returns a result that replaces the dynamic FileChanged watch list.
func WatchPaths(paths []string) Output {
	return results{}.WatchPaths(paths)
}
