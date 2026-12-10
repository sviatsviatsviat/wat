package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Load reads the .wat/*.toml files in watDir, registers the checks and hooks
// of the modules with build, which binds their settings from those files
// through the setting.Store it is given, and validates the files against what
// the modules bound. It returns an error describing every invalid file, in
// file name order: a file that names no module that asks build's Store for its
// settings, an unknown check or key, a check table without enabled, a value of
// the wrong type or that a setting rejects, or invalid TOML. A watDir with no
// config files yields a Config without checks or hooks.
func Load(watDir string, build func(setting.Store) *modules.Registry, deps Deps) (*Config, error) {
	entries, err := deps.ReadDir(watDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", watDir, err)
	}

	files, sources := readFiles(watDir, entries, deps)
	r := build(sources)

	var errs []error
	for _, f := range files {
		src, ok := sources[f.stem]
		switch {
		case !ok || !src.asked:
			err = fmt.Errorf("no module named %q", f.stem)
		case f.err != nil:
			err = f.err
		default:
			err = validate(src)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.name, err))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return &Config{Checks: r.Checks(), Hooks: r.Hooks()}, nil
}

// The keys of a module's file that the loader owns: the table of the checks,
// the table of the hooks' settings, and the key of a check's table that
// switches it on or off, which is not one of the check's settings.
const (
	checksKey  = "checks"
	hooksKey   = "hooks"
	enabledKey = "enabled"
)

// tableOf returns the table that a TOML decoder yields for raw, and false when
// raw is not one. It is nil for a nil raw.
func tableOf(raw any) (map[string]any, bool) {
	t, ok := raw.(map[string]any)
	return t, ok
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

// file is one module file of .wat/: its name, its stem, which names the
// module, and why it could not be read or decoded.
type file struct {
	name, stem string
	err        error
}

// decode returns the keys of a module file's TOML text.
func decode(data []byte) (map[string]any, error) {
	var file map[string]any
	if _, err := toml.Decode(string(data), &file); err != nil {
		return nil, err
	}
	return file, nil
}
