package config

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/BurntSushi/toml"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// enabledKey is the key of a check's table that the loader owns: it switches
// the check on or off, and is not one of the check's settings.
const enabledKey = "enabled"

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
	// Settings is the value Module.Settings returned with the keys of the
	// file's [hooks] table read into it, for the module's hooks to read
	// through common.Env.Settings. It is nil when the module takes none.
	Settings setting.Settings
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

func parse(m modules.Module, data []byte) (Enabled, error) {
	var file map[string]any
	if _, err := toml.Decode(string(data), &file); err != nil {
		return Enabled{}, err
	}

	var problems []string
	for key := range file {
		if key != "checks" && key != "hooks" {
			problems = append(problems, "unknown key "+key)
		}
	}

	// Every table is read and validated, enabled or not, so that a typo does
	// not wait until the check is switched on.
	decoded := map[string]EnabledCheck{}
	checks, ok := tableOf(file["checks"])
	if _, present := file["checks"]; present && !ok {
		problems = append(problems, "checks: want a table, got "+setting.Describe(file["checks"]))
	}
	for name, raw := range checks {
		ec, enabled, errs := readCheck(m, name, raw)
		for _, err := range errs {
			problems = append(problems, err.Error())
		}
		if enabled {
			decoded[name] = ec
		}
	}

	settings, errs := readHooks(m, file)
	for _, err := range errs {
		problems = append(problems, err.Error())
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return Enabled{}, errors.New(strings.Join(problems, "; "))
	}

	out := Enabled{Module: m, Settings: settings}
	for _, c := range m.Checks {
		if ec, ok := decoded[c.Name]; ok {
			out.Checks = append(out.Checks, ec)
		}
	}
	return out, nil
}

// readCheck reads the table raw of the check named name of m: enabled, which
// is required, and the rest into the check's settings. It returns the check
// with the function that runs it, whether the table enables it and every
// problem of the table.
func readCheck(m modules.Module, name string, raw any) (ec EnabledCheck, enabled bool, errs []error) {
	path := "checks." + name
	c, ok := checkNamed(m, name)
	if !ok {
		return ec, false, []error{fmt.Errorf("module %q has no check %q (checks: %s)", m.Name, name, listOrNone(checkNames(m)))}
	}
	table, ok := tableOf(raw)
	if !ok {
		return ec, false, []error{fmt.Errorf("%s: want a table, got %s", path, setting.Describe(raw))}
	}
	rest := maps.Clone(table)
	delete(rest, enabledKey)
	switch v, present := table[enabledKey]; {
	case !present:
		errs = append(errs, fmt.Errorf("%s: %s is required", path, enabledKey))
	default:
		if enabled, ok = v.(bool); !ok {
			errs = append(errs, fmt.Errorf("%s.%s: want a boolean, got %s", path, enabledKey, setting.Describe(v)))
		}
	}
	s, run := c.Instance()
	if s == nil {
		for _, key := range slices.Sorted(maps.Keys(rest)) {
			errs = append(errs, fmt.Errorf("unknown key %s.%s", path, key))
		}
	} else {
		errs = append(errs, setting.Read(s, path, rest)...)
	}
	return EnabledCheck{Check: c, Run: run}, enabled, errs
}

// readHooks reads the [hooks] table of file into the settings of m. The
// settings are nil when m takes none, and then a [hooks] table is an unknown
// key. A file without the table gets the defaults.
func readHooks(m modules.Module, file map[string]any) (setting.Settings, []error) {
	raw, present := file["hooks"]
	if m.Settings == nil {
		if present {
			return nil, []error{errors.New("unknown key hooks")}
		}
		return nil, nil
	}
	table, ok := tableOf(raw)
	if present && !ok {
		return nil, []error{fmt.Errorf("hooks: want a table, got %s", setting.Describe(raw))}
	}
	s := m.Settings()
	return s, setting.Read(s, "hooks", table)
}

// tableOf returns the table that a TOML decoder yields for raw, and false when
// raw is not one. It is nil for a nil raw.
func tableOf(raw any) (map[string]any, bool) {
	t, ok := raw.(map[string]any)
	return t, ok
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
