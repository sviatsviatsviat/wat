package config

import "github.com/sviatsviatsviat/wat/internal/setting"

// store is the setting.Store of one project: the fileSource of each module
// file, by module name, and of each module without a file that asked for one.
type store map[string]*fileSource

// Module returns the fileSource of the module's file, or a new one without
// keys, which yields the defaults, for a module without a file, and records
// that the module asked for it.
func (s store) Module(name string) setting.Source {
	src, ok := s[name]
	if !ok {
		src = newFileSource(name, nil, false)
		s[name] = src
	}
	src.asked = true
	return src
}
