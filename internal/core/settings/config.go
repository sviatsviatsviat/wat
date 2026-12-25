package settings

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// Config is the content of a repository's .wat.json, which the settings of
// modules are bound from.
type Config struct {
	raw   map[string]jsontext.Value
	names []string
	bound []any
	errs  []error
}

// Parse reads data, a JSON object with one member for each module and for each
// setting of the whole repository.
func Parse(data []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(data, &c.raw); err != nil {
		return nil, err
	}
	return &c, nil
}

// BindSettings merges the member name over s, a pointer to its defaults, then
// calls a non-nil validate. Arrays replace, null zeroes. Validate reports the
// problems.
func (c *Config) BindSettings(name string, s any, validate func() error) {
	c.names = append(c.names, name)
	c.bound = append(c.bound, s)
	if table := c.raw[name]; len(table) > 0 {
		if err := json.Unmarshal(table, s, json.RejectUnknownMembers(true)); err != nil {
			c.errs = append(c.errs, fmt.Errorf("%s: %w", name, err))
			return
		}
	}
	if validate == nil {
		return
	}
	// Field joins even a single error.
	if joined, ok := Field(name, validate()).(interface{ Unwrap() []error }); ok {
		c.errs = append(c.errs, joined.Unwrap()...)
	}
}

// Validate joins the problems of every bound module, and each object that no
// module bound, as "<path>: <problem>" lines in sorted order.
func (c *Config) Validate(path string) error {
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(c.raw)) {
		if !slices.Contains(c.names, name) {
			problems = append(problems, fmt.Sprintf("no module named %q", name))
		}
	}
	for _, err := range c.errs {
		problems = append(problems, err.Error())
	}
	slices.Sort(problems)
	errs := make([]error, len(problems))
	for i, p := range problems {
		errs[i] = fmt.Errorf("%s: %s", path, p)
	}
	return errors.Join(errs...)
}

// Encode returns every bound module's settings as an indented JSON object.
// It is meaningful only after Validate returned nil.
func (c *Config) Encode() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, s := range c.bound {
		raw, err := json.Marshal(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.names[i], err)
		}
		if i > 0 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(&buf, "%s:%s", strconv.Quote(c.names[i]), raw)
	}
	buf.WriteByte('}')
	out := jsontext.Value(buf.Bytes())
	// Indent also rejects a name that strconv.Quote escaped the Go way.
	if err := out.Indent(jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
