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

// Validate builds the modules at their defaults and reports why they are
// unusable: an invalid or repeated module name, an invalid, repeated or
// reserved (enabled, hooks) check name, or a hook targeting no native event.
// Valid names are lower-case letters and digits in hyphen-separated groups.
// wat does not check these at run time.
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
