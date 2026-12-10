package config

func newFileSource(file map[string]any) *fileSource {
	return &fileSource{file: file, bound: map[string]bool{}}
}
