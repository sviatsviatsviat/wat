package hooktest

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

var validName = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)

// Validate builds the modules with everything switched on and reports invalid,
// repeated or reserved names, and hooks that no agent of agents adapts.
func Validate(agents *common.Registry, build func(settings.Config) *modules.Registry) error {
	cfg := &allOn{}
	r := build(cfg)

	seen := make(map[string]bool, len(cfg.Asked))
	for _, name := range cfg.Asked {
		if !validName.MatchString(name) {
			return fmt.Errorf("module name %q is invalid: use lowerCamelCase: ASCII letters and digits, starting with a lower-case letter", name)
		}
		if seen[name] {
			return fmt.Errorf("module %q is defined more than once", name)
		}
		seen[name] = true
	}

	checks := map[string]bool{}
	for _, c := range r.Checks() {
		module, key, _ := strings.Cut(c.Name, ".")
		if !validName.MatchString(key) {
			return fmt.Errorf("module %q: check name %q is invalid: use lowerCamelCase: ASCII letters and digits, starting with a lower-case letter", module, key)
		}
		if key == "enabled" || key == "hooks" {
			return fmt.Errorf("module %q: check name %q is reserved for the module's own keys", module, key)
		}
		if checks[c.Name] {
			return fmt.Errorf("module %q: check %q is defined more than once", module, key)
		}
		checks[c.Name] = true
	}

	doctors := agents.Doctors()
	for i, h := range r.Hooks() {
		adapts := func(d common.Doctor) bool {
			native, ok := d.PortableAdapter(h)
			return ok && len(native.Targets()) > 0
		}
		if !slices.ContainsFunc(doctors, adapts) {
			return fmt.Errorf("no agent adapts hook %d", i+1)
		}
	}
	return nil
}
