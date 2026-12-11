package settingtest

import (
	"encoding/json/jsontext"
	"fmt"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Source is a setting.Source for tests: it merges the JSON object of each of
// Tables over the settings it is given, with setting.Decode, and appends the
// problems to Errs. A table that Tables omits, and the zero Source, yield the
// defaults. The zero Source enables its module and every check.
type Source struct {
	// Module is the name of the module. Config.Module sets it to the name it
	// is given when it is empty.
	Module string
	// Tables holds the JSON object of each table, by the name of its check or
	// "hooks". Nil holds none.
	Tables map[string]string
	// Off holds the names of the checks that are not enabled. Nil holds none.
	Off []string
	// Disabled is true for a module that is not enabled, with all its checks.
	Disabled bool
	// Errs collects every problem that a decode reported, in order.
	Errs []error
}

// Name returns Module.
func (src *Source) Name() string {
	return src.Module
}

// Enabled reports whether the module is enabled: false when Disabled is set.
func (src *Source) Enabled() bool {
	return !src.Disabled
}

// Check merges the table of the check name over s, unless s is nil, and
// reports whether the module is enabled and Off omits name.
func (src *Source) Check(name string, s any) bool {
	if s != nil {
		src.decode(name, s)
	}
	return !src.Disabled && !slices.Contains(src.Off, name)
}

// Hooks merges the table "hooks" over s.
func (src *Source) Hooks(s any) {
	src.decode("hooks", s)
}

func (src *Source) decode(key string, s any) {
	path := key
	if src.Module != "" {
		path = fmt.Sprintf("%s.%s", src.Module, key)
	}
	if err := setting.Decode(path, jsontext.Value(src.Tables[key]), s); err != nil {
		src.Errs = append(src.Errs, err)
	}
}
