package hooktest

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

var validName = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)

// Validate registers the modules at their defaults and reports invalid,
// repeated or reserved names, of disabled checks too, and hooks that target no
// native event of agents.
func Validate(agents *common.Registry, register func(modules.Registrar, settings.Config)) error {
	cfg := &settingstest.Config{}
	r := &recorder{Registry: modules.NewRegistry(agents)}
	register(r, cfg)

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
	for _, c := range r.checks {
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

	for i, h := range r.Hooks() {
		if len(h.Targets()) == 0 {
			return fmt.Errorf("hook %d targets no native event", i+1)
		}
	}
	return nil
}
