package settingtest

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Source is a setting.Source for tests: it reads the table of each path of
// Tables, such as "checks.size" or "hooks", with setting.Read and appends the
// problems to Errs. A path that Tables omits, and the zero Source, yield the
// defaults. The zero Source enables its module and every check.
type Source struct {
	// Tables holds the table of each path. Nil holds none.
	Tables map[string]setting.Table
	// Off holds the names of the checks that are not enabled. Nil holds none.
	Off []string
	// Disabled is true for a module that is not enabled, with all its checks.
	Disabled bool
	// Errs collects every problem that a read reported, in order.
	Errs []error
}

// Enabled reports whether the module is enabled: false when Disabled is set.
func (src *Source) Enabled() bool {
	return !src.Disabled
}

// CheckEnabled reports whether the module is enabled and Off omits name.
func (src *Source) CheckEnabled(name string) bool {
	return !src.Disabled && !slices.Contains(src.Off, name)
}

// Check reads the table at "checks.<name>" into s.
func (src *Source) Check(name string, s setting.Settings) {
	src.read("checks."+name, s)
}

// Hooks reads the table at "hooks" into s.
func (src *Source) Hooks(s setting.Settings) {
	src.read("hooks", s)
}

func (src *Source) read(path string, s setting.Settings) {
	src.Errs = append(src.Errs, setting.Read(s, path, src.Tables[path])...)
}
