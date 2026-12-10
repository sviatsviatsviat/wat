package initproj

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// moduleConfig is the setting.Source of one module in wat init: the config
// file that the module contributes to while it registers. It records the
// module's header, each check it declares with its summary, and the Doc of
// each table it binds, with every setting at its default, or why the table
// cannot be written; template writes the file from it.
type moduleConfig struct {
	name   string
	header string
	// checks holds each check the module declared, in order.
	checks []declaredCheck
	// docs holds the Doc of each table the module bound, by path, such as
	// "hooks" or "checks.size".
	docs map[string]setting.Doc
	errs []error
}

// Name returns the name of the module.
func (m *moduleConfig) Name() string { return m.name }

// Enabled reports true: the file wat init writes enables the module.
func (*moduleConfig) Enabled() bool { return true }

// SetConfigHeader records summary as the module's header.
func (m *moduleConfig) SetConfigHeader(summary string) { m.header = summary }

// Check records the check named name with its summary and the defaults of its
// [checks.<name>] table in s, unless s is nil, and reports true: the file
// enables every check.
func (m *moduleConfig) Check(name, summary string, s setting.Settings) bool {
	m.checks = append(m.checks, declaredCheck{name: name, summary: summary})
	if s != nil {
		m.record(fmt.Sprintf("checks.%s", name), fmt.Sprintf("check %s", name), s)
	}
	return true
}

// Hooks records the defaults of the [hooks] table in s.
func (m *moduleConfig) Hooks(s setting.Settings) {
	m.record("hooks", "hooks", s)
}

func (m *moduleConfig) record(table, what string, s setting.Settings) {
	setting.Defaults(s)
	doc, err := setting.Write(s)
	if err != nil {
		m.errs = append(m.errs, fmt.Errorf("%s settings: %w", what, err))
		return
	}
	m.docs[table] = doc
}
