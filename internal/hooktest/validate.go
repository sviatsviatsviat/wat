package hooktest

import (
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/modules"
)

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Validate reports why mods is not a usable module list: a module or check
// with an invalid or repeated name, or a hook that targets no native event. A name is valid when it is lower-case letters
// and digits in groups separated by single hyphens, which keeps it safe as a
// file stem, a bare TOML key and a "module/check" argument. It returns nil for
// an empty list. These are mistakes in the modules compiled into wat, so a test
// of the compiled list catches them before a release; wat does not check them
// when it runs.
func Validate(mods []modules.Module) error {
	seen := make(map[string]bool, len(mods))
	for _, m := range mods {
		if !validName.MatchString(m.Name) {
			return fmt.Errorf("module name %q is invalid: use lower-case letters, digits and single hyphens", m.Name)
		}
		if seen[m.Name] {
			return fmt.Errorf("module %q is defined more than once", m.Name)
		}
		seen[m.Name] = true

		checks := make(map[string]bool, len(m.Checks))
		for _, c := range m.Checks {
			if !validName.MatchString(c.Name) {
				return fmt.Errorf("module %q: check name %q is invalid: use lower-case letters, digits and single hyphens", m.Name, c.Name)
			}
			if checks[c.Name] {
				return fmt.Errorf("module %q: check %q is defined more than once", m.Name, c.Name)
			}
			checks[c.Name] = true
		}

		for i, h := range m.Hooks {
			if len(h.Targets()) == 0 {
				return fmt.Errorf("module %q: hook %d targets no native event", m.Name, i+1)
			}
		}
	}
	return nil
}
