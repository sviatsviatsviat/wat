package config

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// File holds the module objects read from a repository's .wat.json and the
// settings the modules bound while they registered. It is the setting.Config
// of the project.
type File struct {
	// modules holds the raw object of each top-level key of the file.
	modules map[string]jsontext.Value
	// sources holds the Source of each module that asked for one, by name;
	// order lists them in the order they asked.
	sources map[string]*fileSource
	order   []*fileSource
}

// Module returns the Source of the module named name, which reads the module's
// object of the file, or the defaults when the file omits it, and records that
// the module asked for it. A module that asks twice gets the first Source.
func (f *File) Module(name string, on bool) setting.Source {
	if src, ok := f.sources[name]; ok {
		return src
	}
	src := newFileSource(name, on, f.modules[name])
	f.sources[name] = src
	f.order = append(f.order, src)
	return src
}

// Validate returns every problem of the file, one per line and in sorted
// order, each prefixed with the file name: the keys that name no module, and
// for each module that registered its own problems (see fileSource.problems).
// Call it after registration and before execution.
func (f *File) Validate() error {
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(f.modules)) {
		if _, ok := f.sources[name]; !ok {
			problems = append(problems, fmt.Sprintf("no module named %q", name))
		}
	}
	for _, src := range f.order {
		problems = append(problems, src.problems()...)
	}
	slices.Sort(problems)
	errs := make([]error, len(problems))
	for i, p := range problems {
		errs[i] = fmt.Errorf("%s: %s", project.FileName, p)
	}
	return errors.Join(errs...)
}

// Encode returns the effective configuration of the modules that registered:
// the file merged over the defaults, as JSON that Read reads back to the same
// settings. Call it only after Validate found no problem.
func (f *File) Encode() ([]byte, error) {
	return encode(f.order)
}

// newFileSource returns the fileSource of the module named name, whose object
// in the file is raw, nil when the file omits it. The module is enabled when
// the object says so, and otherwise when on is true. An object that is not
// one is a problem, and the module then has its defaults.
func newFileSource(name string, on bool, raw jsontext.Value) *fileSource {
	f := &fileSource{name: name, enabled: on}
	if raw == nil {
		return f
	}
	if f.members = f.object(name, raw); f.members == nil {
		return f
	}
	if b, present := f.members[enabledKey]; present {
		f.enabled = f.boolean(fmt.Sprintf("%s.%s", name, enabledKey), b, on)
	}
	return f
}
