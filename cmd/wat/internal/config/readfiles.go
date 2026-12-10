package config

// newFileSource returns the fileSource of a module whose file holds the keys
// file, or of a module without a file when present is false.
func newFileSource(file map[string]any, present bool) *fileSource {
	return &fileSource{file: file, present: present, bound: map[string]bool{}}
}
