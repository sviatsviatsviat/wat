package initproj

import "github.com/sviatsviatsviat/wat/internal/setting"

// defaultsStore is the setting.Store of wat init: the moduleDefaults of each
// module, by name.
type defaultsStore map[string]*moduleDefaults

// Module returns the moduleDefaults of the module named name.
func (s defaultsStore) Module(name string) setting.Source {
	return s.of(name)
}

// of returns the moduleDefaults of the module named name, which holds no
// table until the module binds one.
func (s defaultsStore) of(name string) *moduleDefaults {
	d, ok := s[name]
	if !ok {
		d = &moduleDefaults{docs: map[string]setting.Doc{}}
		s[name] = d
	}
	return d
}
