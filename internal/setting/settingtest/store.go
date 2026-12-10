package settingtest

import "github.com/sviatsviatsviat/wat/internal/setting"

// Store is a setting.Store for tests: the Source of each module is its entry,
// and a module the Store omits gets a new zero Source, which yields the
// defaults. A nil Store holds no module.
type Store map[string]*Source

// Module returns the Source of the module named name, with its Module set to
// name when it is empty.
func (s Store) Module(name string) setting.Source {
	src, ok := s[name]
	if !ok {
		return &Source{Module: name}
	}
	if src.Module == "" {
		src.Module = name
	}
	return src
}
