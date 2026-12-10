package config

import (
	"fmt"
	"maps"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// fileSource is the setting.Source of one module: the decoded keys of its
// .wat/<module>.toml, which are nil for a module without a file. It records
// the tables a module binds and their problems, which Load reports with the
// file's other problems.
type fileSource struct {
	file map[string]any
	// present is whether the module has a file, which enables the module.
	present bool
	// bound holds the path of each table that the module bound, such as
	// "hooks" or "checks.size".
	bound map[string]bool
	errs  []error
}

// Enabled reports whether the module has a file.
func (f *fileSource) Enabled() bool {
	return f.present
}

// CheckEnabled reports whether the module has a file whose [checks.<name>]
// table sets enabled to true.
func (f *fileSource) CheckEnabled(name string) bool {
	checks, _ := tableOf(f.file[checksKey])
	table, _ := tableOf(checks[name])
	on, _ := table[enabledKey].(bool)
	return f.present && on
}

// Check reads the keys of the [checks.<name>] table other than enabled into s.
// A table of the wrong type leaves the defaults, and validate reports it.
func (f *fileSource) Check(name string, s setting.Settings) {
	checks, _ := tableOf(f.file[checksKey])
	table, _ := tableOf(checks[name])
	rest := maps.Clone(table)
	delete(rest, enabledKey)
	f.read(fmt.Sprintf("%s.%s", checksKey, name), s, rest)
}

// Hooks reads the [hooks] table into s. A value of the wrong type leaves the
// defaults, and validate reports it.
func (f *fileSource) Hooks(s setting.Settings) {
	table, _ := tableOf(f.file[hooksKey])
	f.read(hooksKey, s, table)
}

func (f *fileSource) read(path string, s setting.Settings, t map[string]any) {
	f.bound[path] = true
	f.errs = append(f.errs, setting.Read(s, path, t)...)
}
