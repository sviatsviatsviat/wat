package config

// newFileSource returns the fileSource of the module named name, whose file
// holds the keys file, or of a module without a file when present is false.
func newFileSource(name string, file map[string]any, present bool) *fileSource {
	return &fileSource{name: name, file: file, present: present, bound: map[string]bool{}}
}
