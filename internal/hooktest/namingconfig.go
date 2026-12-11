package hooktest

import (
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

// namingConfig is a setting.Config that records the name of each module that
// asks for its Source, in order, repeats included. It hands out the Source of
// inner when it has one, and otherwise a Source that enables every module and
// check and yields the defaults.
type namingConfig struct {
	inner setting.Config
	names []string
}

// Module records name and returns the Source of inner for it, or one that
// enables the module.
func (c *namingConfig) Module(name string, on bool) setting.Source {
	c.names = append(c.names, name)
	if c.inner != nil {
		return c.inner.Module(name, on)
	}
	return &settingtest.Source{Module: name}
}
