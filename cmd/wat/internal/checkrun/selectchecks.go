package checkrun

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// selectChecks resolves args against the enabled checks of cfg. all lists
// every module wat knows so that an argument for a module the repository has
// not enabled gets a message that says so.
func selectChecks(cfg *config.Config, all []modules.Module, args []string) ([]selection, error) {
	enabled := make(map[string]config.Enabled, len(cfg.Modules))
	for _, m := range cfg.Modules {
		enabled[m.Module.Name] = m
	}
	known := make(map[string]modules.Module, len(all))
	for _, m := range all {
		known[m.Name] = m
	}

	wholeModule := map[string]bool{}
	wantedChecks := map[string]map[string]bool{}
	for _, arg := range args {
		modName, checkName, hasCheck := strings.Cut(arg, "/")
		if modName == "" || (hasCheck && checkName == "") || strings.Contains(checkName, "/") {
			return nil, fmt.Errorf("invalid argument %q: want module or module/check", arg)
		}
		if _, ok := known[modName]; !ok {
			return nil, fmt.Errorf("unknown module %q", modName)
		}
		e, ok := enabled[modName]
		if !ok {
			return nil, fmt.Errorf("module %q is not enabled: create .wat/%s%s", modName, modName, config.Ext)
		}
		if !hasCheck {
			wholeModule[modName] = true
			continue
		}
		if !hasCheckNamed(known[modName], checkName) {
			return nil, fmt.Errorf("module %q has no check %q", modName, checkName)
		}
		if !slices.ContainsFunc(e.Checks, func(c checksapi.Check) bool { return c.Name == checkName }) {
			return nil, fmt.Errorf("check %s/%s is not enabled in .wat/%s%s", modName, checkName, modName, config.Ext)
		}
		if wantedChecks[modName] == nil {
			wantedChecks[modName] = map[string]bool{}
		}
		wantedChecks[modName][checkName] = true
	}

	var out []selection
	for _, m := range cfg.Modules {
		for _, c := range m.Checks {
			if len(args) == 0 || wholeModule[m.Module.Name] || wantedChecks[m.Module.Name][c.Name] {
				out = append(out, selection{module: m.Module.Name, check: c})
			}
		}
	}
	return out, nil
}

type selection struct {
	module string
	check  checksapi.Check
}

func hasCheckNamed(m modules.Module, name string) bool {
	for _, c := range m.Checks {
		if c.Name == name {
			return true
		}
	}
	return false
}
