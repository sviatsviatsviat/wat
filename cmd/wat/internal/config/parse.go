package config

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

func parse(m modules.Module, data []byte) (Enabled, error) {
	var file map[string]any
	if _, err := toml.Decode(string(data), &file); err != nil {
		return Enabled{}, err
	}

	var problems []string
	for key := range file {
		if key != "checks" && key != "hooks" {
			problems = append(problems, "unknown key "+key)
		}
	}

	// Every table is read and validated, enabled or not, so that a typo does
	// not wait until the check is switched on.
	decoded := map[string]checksapi.Check{}
	checks, ok := tableOf(file["checks"])
	if _, present := file["checks"]; present && !ok {
		problems = append(problems, "checks: want a table, got "+setting.Describe(file["checks"]))
	}
	for name, raw := range checks {
		c, enabled, errs := readCheck(m, name, raw)
		for _, err := range errs {
			problems = append(problems, err.Error())
		}
		if enabled {
			decoded[name] = c
		}
	}

	settings, errs := readHooks(m, file)
	for _, err := range errs {
		problems = append(problems, err.Error())
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return Enabled{}, errors.New(strings.Join(problems, "; "))
	}

	out := Enabled{Module: m, Settings: settings}
	for _, c := range m.Checks {
		if ec, ok := decoded[c.Name]; ok {
			out.Checks = append(out.Checks, ec)
		}
	}
	return out, nil
}

// readHooks reads the [hooks] table of file into the settings of m. The
// settings are nil when m takes none, and then a [hooks] table is an unknown
// key. A file without the table gets the defaults.
func readHooks(m modules.Module, file map[string]any) (setting.Settings, []error) {
	raw, present := file["hooks"]
	if m.Settings == nil {
		if present {
			return nil, []error{errors.New("unknown key hooks")}
		}
		return nil, nil
	}
	table, ok := tableOf(raw)
	if present && !ok {
		return nil, []error{fmt.Errorf("hooks: want a table, got %s", setting.Describe(raw))}
	}
	s := m.Settings()
	return s, setting.Read(s, "hooks", table)
}

// tableOf returns the table that a TOML decoder yields for raw, and false when
// raw is not one. It is nil for a nil raw.
func tableOf(raw any) (map[string]any, bool) {
	t, ok := raw.(map[string]any)
	return t, ok
}
