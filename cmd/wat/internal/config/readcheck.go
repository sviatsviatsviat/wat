package config

import (
	"fmt"
	"maps"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// readCheck reads the table raw of the check named name of m: enabled, which
// is required, and the rest into the check's settings. It returns the check,
// whether the table enables it and every problem of the table.
func readCheck(m modules.Module, name string, raw any) (c checksapi.Check, enabled bool, errs []error) {
	path := "checks." + name
	c, ok := checkNamed(m, name)
	if !ok {
		return c, false, []error{fmt.Errorf("module %q has no check %q (checks: %s)", m.Name, name, listOrNone(checkNames(m)))}
	}
	table, ok := tableOf(raw)
	if !ok {
		return c, false, []error{fmt.Errorf("%s: want a table, got %s", path, setting.Describe(raw))}
	}
	rest := maps.Clone(table)
	delete(rest, enabledKey)
	switch v, present := table[enabledKey]; {
	case !present:
		errs = append(errs, fmt.Errorf("%s: %s is required", path, enabledKey))
	default:
		if enabled, ok = v.(bool); !ok {
			errs = append(errs, fmt.Errorf("%s.%s: want a boolean, got %s", path, enabledKey, setting.Describe(v)))
		}
	}
	errs = append(errs, setting.Read(c, path, rest)...)
	return c, enabled, errs
}

// enabledKey is the key of a check's table that the loader owns: it switches
// the check on or off, and is not one of the check's settings.
const enabledKey = "enabled"

func checkNamed(m modules.Module, name string) (checksapi.Check, bool) {
	for _, c := range m.Checks {
		if c.Name == name {
			return c, true
		}
	}
	return checksapi.Check{}, false
}

func checkNames(m modules.Module) []string {
	names := make([]string, len(m.Checks))
	for i, c := range m.Checks {
		names[i] = c.Name
	}
	return names
}
