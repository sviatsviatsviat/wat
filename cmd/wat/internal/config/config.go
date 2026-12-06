package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/BurntSushi/toml"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Ext is the suffix of a module's config file.
const Ext = ".toml"

// Deps holds the file system functions Load uses.
type Deps struct {
	// ReadDir lists a directory, as os.ReadDir does.
	ReadDir func(string) ([]os.DirEntry, error)
	// ReadFile reads a file, as os.ReadFile does.
	ReadFile func(string) ([]byte, error)
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{ReadDir: os.ReadDir, ReadFile: os.ReadFile}
}

// Config is the validated module configuration of one repository.
type Config struct {
	// Modules holds one entry per module whose config file exists, in the
	// order of the module list given to Load.
	Modules []Enabled
}

// Enabled is a module the repository turned on.
type Enabled struct {
	// Module is the enabled module.
	Module modules.Module
	// Checks are the module's checks that the config enables, in the
	// module's own order. It is empty when the file enables none.
	Checks []checksapi.Check
}

// Targets returns the native events that the hooks of the enabled modules
// handle: the union of their Targets, without duplicates, ordered by
// agent and then event name. It is empty when no hook is enabled, and for a
// nil Config.
func (c *Config) Targets() []common.Target {
	if c == nil {
		return nil
	}
	var out []common.Target
	for _, m := range c.Modules {
		for _, h := range m.Module.Hooks {
			for _, t := range h.Targets() {
				if !slices.ContainsFunc(out, func(o common.Target) bool { return o.Agent == t.Agent && o.Event == t.Event }) {
					out = append(out, t)
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b common.Target) int {
		return cmp.Or(strings.Compare(a.Agent, b.Agent), strings.Compare(a.Event, b.Event))
	})
	return out
}

// Events returns the sorted, deduplicated names of the native events of agent
// that the hooks of the enabled modules handle: what wat install registers for agent. It is
// empty when no hook of an enabled module targets agent.
func (c *Config) Events(agent string) []string {
	var out []string
	for _, t := range c.Targets() {
		if t.Agent == agent {
			out = append(out, t.Event)
		}
	}
	return out
}

// file is the TOML schema of a module's config file.
type file struct {
	Checks map[string]entry `toml:"checks"`
}

// entry is the table of one check.
type entry struct {
	Enabled *bool `toml:"enabled"`
}

// Load reads the .wat/*.toml files in watDir and validates them against mods.
// It returns an error describing every invalid file, in file name order: a
// file that names no module in mods, an unknown check or key, a check table
// without enabled, or invalid TOML. A watDir with no config files yields a
// Config with no modules.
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

func parse(m modules.Module, data []byte) (Enabled, error) {
	var f file
	md, err := toml.Decode(string(data), &f)
	if err != nil {
		return Enabled{}, err
	}
	// The decoder matches keys to struct fields case-insensitively and counts
	// them decoded, so validate the spelling of the keys as written.
	if unknown := unknownKeys(md.Keys()); len(unknown) > 0 {
		return Enabled{}, fmt.Errorf("unknown key %s", strings.Join(unknown, ", "))
	}

	var problems []string
	checkNames := make([]string, len(m.Checks))
	for i, c := range m.Checks {
		checkNames[i] = c.Name
	}
	problems = append(problems, tableProblems(m.Name, f.Checks, checkNames)...)
	if len(problems) > 0 {
		sort.Strings(problems)
		return Enabled{}, errors.New(strings.Join(problems, "; "))
	}

	out := Enabled{Module: m}
	for _, c := range m.Checks {
		if e, ok := f.Checks[c.Name]; ok && *e.Enabled {
			out.Checks = append(out.Checks, c)
		}
	}
	return out, nil
}

// tableProblems describes every [checks.<name>] table that names a check the
// module does not have (known lists the names it has) or lacks enabled.
func tableProblems(module string, tables map[string]entry, known []string) []string {
	var problems []string
	for name, e := range tables {
		switch {
		case !slices.Contains(known, name):
			problems = append(problems, fmt.Sprintf("module %q has no check %q (checks: %s)", module, name, listOrNone(known)))
		case e.Enabled == nil:
			problems = append(problems, fmt.Sprintf("checks.%s: enabled is required", name))
		}
	}
	return problems
}

// unknownKeys returns the keys that are not checks, checks.<name> or
// checks.<name>.enabled, skipping keys below one already reported.
func unknownKeys(keys []toml.Key) []string {
	var unknown []string
	var rejected []toml.Key
next:
	for _, k := range keys {
		for _, r := range rejected {
			if len(k) > len(r) && slices.Equal(k[:len(r)], r) {
				continue next
			}
		}
		valid := len(k) >= 1 && k[0] == "checks" && (len(k) <= 2 || (len(k) == 3 && k[2] == "enabled"))
		if !valid {
			rejected = append(rejected, k)
			unknown = append(unknown, k.String())
		}
	}
	return unknown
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
