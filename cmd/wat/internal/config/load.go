package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules"
)

// Load reads the .wat/*.toml files in watDir and validates them against mods.
// It returns an error describing every invalid file, in file name order: a
// file that names no module in mods, an unknown check or key, a check table
// without enabled, a value of the wrong type or that a check's settings
// reject, or invalid TOML. A watDir with no config files yields a Config with
// no modules.
func Load(watDir string, mods []modules.Module, deps Deps) (*Config, error) {
	if err := modules.Validate(mods); err != nil {
		return nil, fmt.Errorf("invalid module list: %w", err)
	}
	entries, err := deps.ReadDir(watDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", watDir, err)
	}

	byName := make(map[string]modules.Module, len(mods))
	for _, m := range mods {
		byName[m.Name] = m
	}
	loaded := make(map[string]Enabled, len(mods))

	var errs []error
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, Ext) {
			continue
		}
		stem := strings.TrimSuffix(name, Ext)
		m, ok := byName[stem]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: no module named %q (known modules: %s)", name, stem, knownModules(mods)))
			continue
		}
		data, err := deps.ReadFile(filepath.Join(watDir, name))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		enabled, err := parse(m, data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		loaded[m.Name] = enabled
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	cfg := &Config{}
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
