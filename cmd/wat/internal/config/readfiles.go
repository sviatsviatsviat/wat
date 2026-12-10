package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// readFiles reads and decodes the module files among entries, the entries of
// watDir, in order, and returns them with the store of those that decoded.
func readFiles(watDir string, entries []os.DirEntry, deps Deps) ([]file, store) {
	var files []file
	sources := store{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, Ext) {
			continue
		}
		f := file{name: name, stem: strings.TrimSuffix(name, Ext)}
		data, err := deps.ReadFile(filepath.Join(watDir, name))
		var keys map[string]any
		if err == nil {
			keys, err = decode(data)
		}
		if f.err = err; err == nil {
			sources[f.stem] = newFileSource(keys)
		}
		files = append(files, f)
	}
	return files, sources
}

// file is one module file of .wat/: its name, its stem, which names the
// module, and why it could not be read or decoded.
type file struct {
	name, stem string
	err        error
}

func newFileSource(file map[string]any) *fileSource {
	return &fileSource{file: file, bound: map[string]bool{}}
}

// decode returns the keys of a module file's TOML text.
func decode(data []byte) (map[string]any, error) {
	var file map[string]any
	if _, err := toml.Decode(string(data), &file); err != nil {
		return nil, err
	}
	return file, nil
}
