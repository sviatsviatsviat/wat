package config

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// The keys of a module's object that the loader owns: the module's switch, the
// object of the settings its hooks share, and, in a check's object, the
// check's switch, none of which is one of the check's settings.
const (
	enabledKey = "enabled"
	hooksKey   = "hooks"
)

// fileSource is the setting.Source of one module: the decoded keys of the
// module's object in .wat.json, which are nil for a module the file omits. It
// records the checks the module made and the tables it bound, with their
// settings, and the problems of them, which File.Validate reports with the
// file's other problems.
type fileSource struct {
	name string
	// members holds the raw value of each key of the module's object.
	members map[string]jsontext.Value
	// enabled is whether the module is switched on.
	enabled bool
	checks  []checkEntry
	// hooks holds the settings the module bound for its hooks, nil when it
	// bound none.
	hooks any
	errs  []error
}

// Name returns the name of the module.
func (f *fileSource) Name() string {
	return f.name
}

// Enabled reports whether the module's enabled key is true, or the module's
// default when the file omits the key.
func (f *fileSource) Enabled() bool {
	return f.enabled
}

// Check records name as a check of the module, merges the keys of its object
// other than enabled over s, unless s is nil, and reports whether the module
// is enabled and the check's enabled key is true or omitted. An object of the
// wrong type leaves the defaults, and problems reports it.
func (f *fileSource) Check(name string, s any) bool {
	path := fmt.Sprintf("%s.%s", f.name, name)
	entry := checkEntry{name: name, enabled: true, settings: s}
	var body jsontext.Value
	if raw, present := f.members[name]; present {
		if members := f.object(path, raw); members != nil {
			if b, present := members[enabledKey]; present {
				entry.enabled = f.boolean(fmt.Sprintf("%s.%s", path, enabledKey), b, true)
			}
			delete(members, enabledKey)
			body = f.rest(path, members)
		}
	}
	if s == nil {
		s = &struct{}{}
	}
	f.decode(path, body, s)
	f.checks = append(f.checks, entry)
	return f.enabled && entry.enabled
}

// Hooks merges the module's hooks object over s. An object of the wrong type
// leaves the defaults, and problems reports it.
func (f *fileSource) Hooks(s any) {
	path := fmt.Sprintf("%s.%s", f.name, hooksKey)
	var body jsontext.Value
	if raw, present := f.members[hooksKey]; present {
		if members := f.object(path, raw); members != nil {
			body = f.rest(path, members)
		}
	}
	f.decode(path, body, s)
	f.hooks = s
}

// problems returns every problem of the module's object: those collected while
// the module bound its tables, a key that is neither enabled, hooks nor a check
// of the module, and a hooks object in a module that binds no hook settings.
// Call it after the module registered.
func (f *fileSource) problems() []string {
	var out []string
	for _, err := range f.errs {
		out = append(out, err.Error())
	}
	names := make([]string, len(f.checks))
	for i, c := range f.checks {
		names[i] = c.name
	}
	for _, key := range slices.Sorted(maps.Keys(f.members)) {
		switch {
		case key == enabledKey:
		case key == hooksKey:
			if f.hooks == nil {
				out = append(out, fmt.Sprintf("unknown key %s.%s", f.name, hooksKey))
			}
		case !slices.Contains(names, key):
			out = append(out, fmt.Sprintf("module %q has no check %q (checks: %s)", f.name, key, listOrNone(names)))
		}
	}
	return out
}

// decode merges body over s and records each problem of the table at path on
// its own, so that File.Validate prefixes and sorts every one.
func (f *fileSource) decode(path string, body jsontext.Value, s any) {
	err := setting.Decode(path, body, s)
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		f.errs = append(f.errs, joined.Unwrap()...)
	} else if err != nil {
		f.errs = append(f.errs, err)
	}
}

// object decodes raw, the value of path, into the raw values of its keys, and
// returns nil, after recording the problem, when raw is not an object.
func (f *fileSource) object(path string, raw jsontext.Value) map[string]jsontext.Value {
	if raw.Kind() != '{' {
		f.errs = append(f.errs, fmt.Errorf("%s: want an object, got %s", path, describe(raw)))
		return nil
	}
	var members map[string]jsontext.Value
	if err := json.Unmarshal(raw, &members); err != nil {
		f.errs = append(f.errs, fmt.Errorf("%s: %w", path, err))
		return nil
	}
	return members
}

// boolean decodes raw, the value of path, as a boolean, and returns def after
// recording the problem when it is not one.
func (f *fileSource) boolean(path string, raw jsontext.Value, def bool) bool {
	var b bool
	if raw.Kind() != 't' && raw.Kind() != 'f' {
		f.errs = append(f.errs, fmt.Errorf("%s: want a boolean, got %s", path, describe(raw)))
		return def
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		f.errs = append(f.errs, fmt.Errorf("%s: %w", path, err))
		return def
	}
	return b
}

// rest returns the JSON object of members, whose keys are sorted so that the
// first problem Decode reports does not depend on map order, or nil when there
// are none.
func (f *fileSource) rest(path string, members map[string]jsontext.Value) jsontext.Value {
	if len(members) == 0 {
		return nil
	}
	body, err := json.Marshal(members, json.Deterministic(true))
	if err != nil {
		f.errs = append(f.errs, fmt.Errorf("%s: %w", path, err))
		return nil
	}
	return body
}

// describe names the type of a JSON value for an error message.
func describe(raw jsontext.Value) string {
	return setting.DescribeKind(raw.Kind())
}

func listOrNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
