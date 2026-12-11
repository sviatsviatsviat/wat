package settingtest

import "github.com/sviatsviatsviat/wat/internal/setting"

// Config is a setting.Config for tests: the Source of each module is its
// entry, and a module the Config omits gets a new zero Source, which yields the
// defaults, enabled as the module's own default says. A nil Config holds no
// module.
type Config map[string]*Source

// Module returns the Source of the module named name, with its Module set to
// name when it is empty.
func (c Config) Module(name string, on bool) setting.Source {
	src, ok := c[name]
	if !ok {
		return &Source{Module: name, Disabled: !on}
	}
	if src.Module == "" {
		src.Module = name
	}
	return src
}
