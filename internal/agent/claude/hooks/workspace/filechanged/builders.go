package filechanged

// WatchPaths returns a result that replaces the dynamic FileChanged watch list.
func WatchPaths(paths []string) Output {
	return output{watchPaths: append([]string{}, paths...)}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}
