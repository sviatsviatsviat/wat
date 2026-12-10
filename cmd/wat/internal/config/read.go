package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Read decodes the module files in watDir once. Bind module settings through
// the returned store, then call Validate to report malformed or unknown entries.
func Read(watDir string, deps Deps) (*Files, error) {
	entries, err := deps.ReadDir(watDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", watDir, err)
	}
	files, sources := readFiles(watDir, entries, deps)
	return &Files{store: sources, files: files}, nil
}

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
			sources[f.stem] = newFileSource(f.stem, keys, true)
		}
		files = append(files, f)
	}
	return files, sources
}

// decode returns the keys of a module file's TOML text.
func decode(data []byte) (map[string]any, error) {
	var file map[string]any
	if _, err := toml.Decode(string(data), &file); err != nil {
		return nil, err
	}
	return file, nil
}
