package hooktest

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Validate builds the modules with build and an empty Config, which leaves
// every module at its defaults, and reports why they are not usable: a module that asks
// the Config for an invalid name or for a name another module asked for, a
// check with an invalid name, a name repeated in its module or the name of a
// key the module's object reserves (enabled and hooks), or a hook that
// targets no native event. A name is valid when it is lower-case letters and
// digits in groups separated by single hyphens, which keeps it safe as a JSON
// key and a "module/check" argument. These are mistakes in
// the modules compiled into wat, so a test of the compiled modules catches
// them before a release; wat does not check them when it runs.
func Validate(build func(settings.Config) *modules.Registry) error {
	cfg := &settingstest.Config{}
	r := build(cfg)

	seen := make(map[string]bool, len(cfg.Asked))
	for _, name := range cfg.Asked {
		if !validName.MatchString(name) {
			return fmt.Errorf("module name %q is invalid: use lower-case letters, digits and single hyphens", name)
		}
		if seen[name] {
			return fmt.Errorf("module %q is defined more than once", name)
		}
		seen[name] = true
	}

	checks := map[string]bool{}
	for _, c := range r.Checks() {
		module, key, _ := strings.Cut(c.Name, "/")
		if !validName.MatchString(key) {
			return fmt.Errorf("module %q: check name %q is invalid: use lower-case letters, digits and single hyphens", module, key)
		}
		if key == "enabled" || key == "hooks" {
			return fmt.Errorf("module %q: check name %q is reserved for the module's own keys", module, key)
		}
		if checks[c.Name] {
			return fmt.Errorf("module %q: check %q is defined more than once", module, key)
		}
		checks[c.Name] = true
	}

	for i, h := range r.Hooks() {
		if len(h.Targets()) == 0 {
			return fmt.Errorf("hook %d targets no native event", i+1)
		}
	}
	return nil
}
