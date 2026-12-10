package initproj

import "github.com/sviatsviatsviat/wat/internal/setting"

// configBuilder is the setting.Store of wat init, which the modules build
// their config files with: the moduleConfig of each module that asked for
// one, by name, and the names in the order the modules asked, which is the
// order wat init writes the files in.
type configBuilder struct {
	order   []string
	modules map[string]*moduleConfig
}

// Module returns the moduleConfig of the module named name, which holds
// nothing until the module contributes to it, and records name the first time.
func (b *configBuilder) Module(name string) setting.Source {
	m, ok := b.modules[name]
	if !ok {
		m = &moduleConfig{name: name, docs: map[string]setting.Doc{}}
		b.modules[name] = m
		b.order = append(b.order, name)
	}
	return m
}
