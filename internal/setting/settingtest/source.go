package settingtest

import "github.com/sviatsviatsviat/wat/internal/setting"

// Source is a setting.Source for tests: it reads the table of each path of
// Tables, such as "checks.size" or "hooks", with setting.Read and appends the
// problems to Errs. A path that Tables omits, and the zero Source, yield the
// defaults.
type Source struct {
	// Tables holds the table of each path. Nil holds none.
	Tables map[string]setting.Table
	// Errs collects every problem that a read reported, in order.
	Errs []error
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
