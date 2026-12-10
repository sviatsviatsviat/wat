package config

import (
	"fmt"
	"maps"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// fileSource is the setting.Source of one module: the decoded keys of its
// .wat/<module>.toml, which are nil for a module without a file. It records
// whether a module asked for it, the checks the module made and the tables it
// bound, and their problems, which Load reports with the file's other
// problems.
type fileSource struct {
	name string
	file map[string]any
	// present is whether the module has a file, which enables the module.
	present bool
	// bound holds the path of each table that the module bound, such as
	// "hooks" or "checks.size".
	bound map[string]bool
	// asked is whether a module asked the store for this source, which a
	// file that names no module of wat lacks.
	asked bool
	// checks holds the name of each check the module made, in order.
	checks []string
	errs   []error
}

// Name returns the name of the module, the stem of its file.
func (f *fileSource) Name() string {
	return f.name
}

// Enabled reports whether the module has a file.
func (f *fileSource) Enabled() bool {
	return f.present
}

// SetConfigHeader does nothing: the header is a comment that wat init writes,
// which the configuration does not read.
func (*fileSource) SetConfigHeader(string) {}

// Check records name as a check of the module, reads the keys of its
// [checks.<name>] table other than enabled into s, unless s is nil, and
// reports whether the module has a file whose table sets enabled to true. A
// table of the wrong type leaves the defaults, and validate reports it.
func (f *fileSource) Check(name, _ string, s setting.Settings) bool {
	if !slices.Contains(f.checks, name) {
		f.checks = append(f.checks, name)
	}
	checks, _ := tableOf(f.file[checksKey])
	table, _ := tableOf(checks[name])
	if s != nil {
		rest := maps.Clone(table)
		delete(rest, enabledKey)
		f.read(fmt.Sprintf("%s.%s", checksKey, name), s, rest)
	}
	on, _ := table[enabledKey].(bool)
	return f.present && on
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
