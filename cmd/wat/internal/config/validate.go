package config

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// validate returns every problem of the file of src: an unknown key or check,
// a value of the wrong type, a check table without enabled, a table that the
// module binds no settings for, and the problems of the settings it bound.
func validate(src *fileSource) error {
	var problems []string
	for key := range src.file {
		if key != checksKey && key != hooksKey {
			problems = append(problems, "unknown key "+key)
		}
	}

	// Every table is read and validated, enabled or not, so that a typo does
	// not wait until the check is switched on.
	checks, ok := tableOf(src.file[checksKey])
	if _, present := src.file[checksKey]; present && !ok {
		problems = append(problems, fmt.Sprintf("%s: want a table, got %s", checksKey, setting.Describe(src.file[checksKey])))
	}
	for name, raw := range checks {
		for _, err := range readCheck(src, name, raw) {
			problems = append(problems, err.Error())
		}
	}

	if raw, present := src.file[hooksKey]; present {
		if _, ok := tableOf(raw); !src.bound[hooksKey] {
			problems = append(problems, "unknown key "+hooksKey)
		} else if !ok {
			problems = append(problems, fmt.Sprintf("%s: want a table, got %s", hooksKey, setting.Describe(raw)))
		}
	}
	for _, err := range src.errs {
		problems = append(problems, err.Error())
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// readCheck checks the enabled key, which is required, of the table raw of the
// check named name of the module of src, and returns every problem of the
// table other than those of the check's settings, which src collected when the
// module bound them. A table with keys besides enabled for a check that binds
// no settings has an unknown key for each.
func readCheck(src *fileSource, name string, raw any) (errs []error) {
	path := fmt.Sprintf("%s.%s", checksKey, name)
	if !slices.Contains(src.checks, name) {
		return []error{fmt.Errorf("module %q has no check %q (checks: %s)", src.name, name, listOrNone(src.checks))}
	}
	table, ok := tableOf(raw)
	if !ok {
		return []error{fmt.Errorf("%s: want a table, got %s", path, setting.Describe(raw))}
	}
	switch v, present := table[enabledKey]; {
	case !present:
		errs = append(errs, fmt.Errorf("%s: %s is required", path, enabledKey))
	default:
		if _, ok = v.(bool); !ok {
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
	return errs
}

func listOrNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
