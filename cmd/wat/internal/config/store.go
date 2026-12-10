package config

import "github.com/sviatsviatsviat/wat/internal/setting"

// store is the setting.Store of one project: the fileSource of each module
// file, by module name.
type store map[string]*fileSource

// Module returns the fileSource of the module's file, or a new one without
// keys, which yields the defaults, for a module without a file.
func (s store) Module(name string) setting.Source {
	src, ok := s[name]
	if !ok {
		src = newFileSource(nil, false)
		s[name] = src
	}
	return src
}
