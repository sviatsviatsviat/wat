package config

import (
	"fmt"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// readCheck reads the enabled key, which is required, of the table raw of the
// check named name of m, and returns whether the table enables the check and
// every problem of the table other than those of the check's settings, which
// src collected when m bound them. A table with keys besides enabled for a
// check that binds no settings has an unknown key for each.
func readCheck(m modules.Module, name string, raw any, src *fileSource) (enabled bool, errs []error) {
	path := fmt.Sprintf("%s.%s", checksKey, name)
	if !hasCheck(m, name) {
		return false, []error{fmt.Errorf("module %q has no check %q (checks: %s)", m.Name, name, listOrNone(checkNames(m)))}
	}
	table, ok := tableOf(raw)
	if !ok {
		return false, []error{fmt.Errorf("%s: want a table, got %s", path, setting.Describe(raw))}
	}
	switch v, present := table[enabledKey]; {
	case !present:
		errs = append(errs, fmt.Errorf("%s: %s is required", path, enabledKey))
	default:
		if enabled, ok = v.(bool); !ok {
			errs = append(errs, fmt.Errorf("%s.%s: want a boolean, got %s", path, enabledKey, setting.Describe(v)))
		}
	}
	if !src.bound[path] {
		for key := range table {
			if key != enabledKey {
				errs = append(errs, fmt.Errorf("unknown key %s.%s", path, key))
			}
		}
	}
	return enabled, errs
}

func hasCheck(m modules.Module, name string) bool {
	return slices.ContainsFunc(m.Checks, func(c checksapi.Check) bool { return c.Name == name })
}

func checkNames(m modules.Module) []string {
	names := make([]string, len(m.Checks))
	for i, c := range m.Checks {
		names[i] = c.Name
	}
	return names
}
