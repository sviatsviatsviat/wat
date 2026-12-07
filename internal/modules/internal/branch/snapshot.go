package branch

// snapshot is a file's text at one point in time.
type snapshot struct {
	text   string
	exists bool
	// skip marks what Changes does not report: a binary file or something
	// that is not a file, such as a directory or a submodule.
	skip bool
}
