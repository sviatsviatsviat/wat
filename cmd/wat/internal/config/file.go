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

// File is a decoded .wat.json and the settings bound to it.
type File struct {
	// raw holds each module object by name.
	raw map[string]jsontext.Value
	// asked lists the BindSettings calls, in order.
	asked []asked
	// errs holds their problems.
	errs []error
}

// BindSettings decodes the module's object over s and records the call and
// each of its problems.
func (f *File) BindSettings(name string, s any) {
	f.asked = append(f.asked, asked{name: name, s: s})
	err := settings.Decode(name, f.raw[name], s)
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		f.errs = append(f.errs, joined.Unwrap()...)
	} else if err != nil {
		f.errs = append(f.errs, err)
	}
}

// Validate returns every problem, sorted, one per line: unbound modules and
// decode errors. Nil means the file is valid.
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

// Encode returns the bound settings as indented JSON, in binding order. Call
// it only after Validate returns nil.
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
	// Indent also rejects a name that strconv.Quote escaped the Go way.
	if err := out.Indent(jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
