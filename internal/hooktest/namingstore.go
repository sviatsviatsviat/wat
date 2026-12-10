package hooktest

import (
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

// namingStore is a setting.Store that enables every module and check, yields
// the defaults, and records the name of each module that asks for its Source,
// in order, repeats included.
type namingStore struct {
	names []string
}

// Module records name and returns a Source that enables the module.
func (s *namingStore) Module(name string) setting.Source {
	s.names = append(s.names, name)
	return &settingtest.Source{Module: name}
}
