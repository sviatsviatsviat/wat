package config

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// File holds the module objects read from a repository's .wat.json and the
// settings the modules merged them into while they registered. It is the
// settings.Config of the project.
type File struct {
	// raw holds the raw object of each top-level key of the file.
	raw map[string]jsontext.Value
	// asked lists the modules that called BindSettings, in order.
	asked []asked
	// errs holds each problem that decoding the modules reported, in order.
	errs []error
}

// BindSettings merges the module's object of the file, or nothing when the file
// omits it, over s with settings.Decode, and records the call. The problems
// are recorded, each on its own, for Validate.
func (f *File) BindSettings(name string, s any) {
	f.asked = append(f.asked, asked{name: name, s: s})
	err := settings.Decode(name, f.raw[name], s)
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		f.errs = append(f.errs, joined.Unwrap()...)
	} else if err != nil {
		f.errs = append(f.errs, err)
	}
}

// Validate returns every problem of the file, one per line and in sorted
// order, each prefixed with the file name: the top-level keys that no module
// asked for, and the problems of decoding the modules. Call it after
// registration and before execution.
func (f *File) Validate() error {
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(f.raw)) {
		if !slices.ContainsFunc(f.asked, func(a asked) bool { return a.name == name }) {
			problems = append(problems, fmt.Sprintf("no module named %q", name))
		}
	}
	for _, err := range f.errs {
		problems = append(problems, err.Error())
	}
	slices.Sort(problems)
	errs := make([]error, len(problems))
	for i, p := range problems {
		errs[i] = fmt.Errorf("%s: %s", project.FileName, p)
	}
	return errors.Join(errs...)
}

// Encode returns the effective configuration of the modules that registered:
// the settings of each, in the order they asked, as JSON indented by two
// spaces that ends with a newline, which Read reads back to the same
// settings. Call it only after Validate found no problem.
func (f *File) Encode() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, a := range f.asked {
		raw, err := json.Marshal(a.s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.name, err)
		}
		if i > 0 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(&buf, "%s:%s", strconv.Quote(a.name), raw)
	}
	buf.WriteByte('}')
	out := jsontext.Value(buf.Bytes())
	// Indent also rejects text that is not JSON, such as a name that
	// strconv.Quote escaped the Go way.
	if err := out.Indent(jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
