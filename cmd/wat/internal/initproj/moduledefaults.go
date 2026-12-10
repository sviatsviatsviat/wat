package initproj

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// moduleDefaults is the setting.Source of one module in wat init: it sets each
// table the module binds to its defaults and records the table's Doc, which
// template writes, or why the table cannot be written.
type moduleDefaults struct {
	// docs holds the Doc of each table the module bound, by path, such as
	// "hooks" or "checks.size".
	docs map[string]setting.Doc
	errs []error
}

// Enabled reports true: the file wat init writes enables the module.
func (*moduleDefaults) Enabled() bool { return true }

// CheckEnabled reports true: the file enables every check.
func (*moduleDefaults) CheckEnabled(string) bool { return true }

// Check records the defaults of the [checks.<name>] table in s.
func (d *moduleDefaults) Check(name string, s setting.Settings) {
	d.record(fmt.Sprintf("checks.%s", name), fmt.Sprintf("check %s", name), s)
}

// Hooks records the defaults of the [hooks] table in s.
func (d *moduleDefaults) Hooks(s setting.Settings) {
	d.record("hooks", "hooks", s)
}

func (d *moduleDefaults) record(table, what string, s setting.Settings) {
	setting.Defaults(s)
	doc, err := setting.Write(s)
	if err != nil {
		d.errs = append(d.errs, fmt.Errorf("%s settings: %w", what, err))
		return
	}
	d.docs[table] = doc
}
