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
	// Checks are the module's checks that the config enables, with their
	// options, in the module's own order. It is empty when the file enables
	// none.
	Checks []EnabledCheck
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

// file is the TOML schema of a module's config file. The tables stay
// undecoded because their keys beyond enabled depend on the check.
type file struct {
	Checks map[string]toml.Primitive `toml:"checks"`
}

// entry is the part of a check's table that every check shares.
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
	optionKeys := make(map[string][]string, len(m.Checks))
	for _, c := range m.Checks {
		opts, err := optionsOf(c)
		if err != nil {
			return Enabled{}, err
		}
		for _, o := range opts {
			optionKeys[c.Name] = append(optionKeys[c.Name], o.key)
		}
	}
	// The decoder matches keys to struct fields case-insensitively and counts
	// them decoded, so validate the spelling of the keys as written.
	if unknown := unknownKeys(md.Keys(), optionKeys); len(unknown) > 0 {
		return Enabled{}, fmt.Errorf("unknown key %s", strings.Join(unknown, ", "))
	}

	// Every table is decoded and validated, enabled or not, so that a typo
	// does not wait until the check is switched on.
	var problems []string
	decoded := make(map[string]EnabledCheck, len(f.Checks))
	for name, prim := range f.Checks {
		c, ok := checkNamed(m, name)
		if !ok {
			problems = append(problems, fmt.Sprintf("module %q has no check %q (checks: %s)", m.Name, name, listOrNone(checkNames(m))))
			continue
		}
		options, enabled, err := decodeTable(md, prim, c)
		if err != nil {
			problems = append(problems, fmt.Sprintf("checks.%s: %s", name, err))
			continue
		}
		if enabled {
			decoded[name] = EnabledCheck{Check: c, Options: options}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return Enabled{}, errors.New(strings.Join(problems, "; "))
	}

	out := Enabled{Module: m}
	for _, c := range m.Checks {
		if ec, ok := decoded[c.Name]; ok {
			out.Checks = append(out.Checks, ec)
		}
	}
	return out, nil
}

// decodeTable decodes the table prim of check c: enabled, which is required,
// and the options, which start at the defaults of c.Options so that a key the
// table omits keeps its default. options is nil when c takes none. The error
// is a decode failure, a missing enabled or the error of the options'
// Validate method.
func decodeTable(md toml.MetaData, prim toml.Primitive, c checksapi.Check) (options any, enabled bool, err error) {
	var e entry
	if err := md.PrimitiveDecode(prim, &e); err != nil {
		return nil, false, err
	}
	if e.Enabled == nil {
		return nil, false, errors.New("enabled is required")
	}
	if c.Options == nil {
		return nil, *e.Enabled, nil
	}
	options = c.Options()
	if err := md.PrimitiveDecode(prim, options); err != nil {
		return nil, false, err
	}
	if v, ok := options.(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return nil, false, err
		}
	}
	return options, *e.Enabled, nil
}

func checkNamed(m modules.Module, name string) (checksapi.Check, bool) {
	for _, c := range m.Checks {
		if c.Name == name {
			return c, true
		}
	}
	return checksapi.Check{}, false
}

func checkNames(m modules.Module) []string {
	names := make([]string, len(m.Checks))
	for i, c := range m.Checks {
		names[i] = c.Name
	}
	return names
}

// unknownKeys returns the keys that are not checks, checks.<name>,
// checks.<name>.enabled or checks.<name>.<option> (or a key below an option,
// as a table or array value has), skipping keys below one already reported.
// optionKeys lists the option keys of each check by name.
func unknownKeys(keys []toml.Key, optionKeys map[string][]string) []string {
	var unknown []string
	var rejected []toml.Key
next:
	for _, k := range keys {
		for _, r := range rejected {
			if len(k) > len(r) && slices.Equal(k[:len(r)], r) {
				continue next
			}
		}
		if !validKey(k, optionKeys) {
			rejected = append(rejected, k)
			unknown = append(unknown, k.String())
		}
	}
	return unknown
}

func validKey(k toml.Key, optionKeys map[string][]string) bool {
	if len(k) < 1 || k[0] != "checks" {
		return false
	}
	if len(k) <= 2 {
		return true
	}
	return (len(k) == 3 && k[2] == "enabled") || slices.Contains(optionKeys[k[1]], k[2])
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
