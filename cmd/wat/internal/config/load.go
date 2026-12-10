package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Load reads the .wat/*.toml files in watDir, builds the modules with build,
// which binds their settings from those files through the setting.Store it is
// given, and validates the files against them. It returns an error describing
// every invalid file, in file name order: a file that names no module that
// build returns, an unknown check or key, a check table without enabled, a
// value of the wrong type or that a setting rejects, or invalid TOML. A watDir
// with no config files yields a Config with no enabled modules. The error is
// also non-nil when build returns an invalid module list (modules.Validate).
func Load(watDir string, build func(setting.Store) []modules.Module, deps Deps) (*Config, error) {
	entries, err := deps.ReadDir(watDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", watDir, err)
	}

	files, sources := readFiles(watDir, entries, deps)
	mods := build(sources)
	if err := modules.Validate(mods); err != nil {
		return nil, fmt.Errorf("invalid module list: %w", err)
	}
	byName := make(map[string]modules.Module, len(mods))
	for _, m := range mods {
		byName[m.Name] = m
	}

	loaded := make(map[string]Enabled, len(mods))
	var errs []error
	for _, f := range files {
		m, ok := byName[f.stem]
		switch {
		case !ok:
			err = fmt.Errorf("no module named %q (known modules: %s)", f.stem, knownModules(mods))
		case f.err != nil:
			err = f.err
		default:
			loaded[m.Name], err = validate(m, sources[f.stem])
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.name, err))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	cfg := &Config{Known: mods}
	for _, m := range mods {
		if e, ok := loaded[m.Name]; ok {
			cfg.Modules = append(cfg.Modules, e)
		}
	}
	return cfg, nil
}

func knownModules(mods []modules.Module) string {
	names := make([]string, len(mods))
	for i, m := range mods {
		names[i] = m.Name
	}
	return listOrNone(names)
}

func listOrNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// The keys of a module's file that the loader owns: the table of the checks,
// the table of the hooks' settings, and the key of a check's table that
// switches it on or off, which is not one of the check's settings.
const (
	checksKey  = "checks"
	hooksKey   = "hooks"
	enabledKey = "enabled"
)

// validate returns the enabled checks of m from the file that src read m's
// settings from, or every problem of the file: an unknown key or check, a
// value of the wrong type, a check table without enabled, a table that m binds
// no settings for, and the problems of the settings m bound.
func validate(m modules.Module, src *fileSource) (Enabled, error) {
	var problems []string
	for key := range src.file {
		if key != checksKey && key != hooksKey {
			problems = append(problems, "unknown key "+key)
		}
	}

	// Every table is read and validated, enabled or not, so that a typo does
	// not wait until the check is switched on.
	enabled := map[string]bool{}
	checks, ok := tableOf(src.file[checksKey])
	if _, present := src.file[checksKey]; present && !ok {
		problems = append(problems, fmt.Sprintf("%s: want a table, got %s", checksKey, setting.Describe(src.file[checksKey])))
	}
	for name, raw := range checks {
		on, errs := readCheck(m, name, raw, src)
		for _, err := range errs {
			problems = append(problems, err.Error())
		}
		enabled[name] = on
	}

	if raw, present := src.file[hooksKey]; present {
		if _, ok := tableOf(raw); !src.bound[hooksKey] {
			problems = append(problems, "unknown key "+hooksKey)
		} else if !ok {
			problems = append(problems, fmt.Sprintf("%s: want a table, got %s", hooksKey, setting.Describe(raw)))
		}
	}
	for _, err := range src.errs {
		problems = append(problems, err.Error())
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return Enabled{}, errors.New(strings.Join(problems, "; "))
	}

	out := Enabled{Module: m}
	for _, c := range m.Checks {
		if enabled[c.Name] {
			out.Checks = append(out.Checks, c)
		}
	}
	return out, nil
}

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

// decode returns the keys of a module file's TOML text.
func decode(data []byte) (map[string]any, error) {
	var file map[string]any
	if _, err := toml.Decode(string(data), &file); err != nil {
		return nil, err
	}
	return file, nil
}
