package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type config struct {
	raw   map[string]jsontext.Value
	names []string
	bound []any
	errs  []error
}

func readConfig(root string) (*config, error) {
	// A missing file is an empty object: every module runs with its defaults.
	path := filepath.Join(root, paths.WatFile)
	data, err := os.ReadFile(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = []byte("{}")
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", paths.WatFile, err)
	}
	return &config{raw: raw}, nil
}

func (c *config) BindSettings(name string, s any) {
	// Problems are recorded, not returned, so the module registers either way.
	c.names = append(c.names, name)
	c.bound = append(c.bound, s)
	err := settings.Decode(name, c.raw[name], s)
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		c.errs = append(c.errs, joined.Unwrap()...)
	} else if err != nil {
		c.errs = append(c.errs, err)
	}
}

func (c *config) validate() error {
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
		errs[i] = fmt.Errorf("%s: %s", paths.WatFile, p)
	}
	return errors.Join(errs...)
}

func (c *config) encode() ([]byte, error) {
	// Meaningful only after validate returned nil.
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

func loadProject(root string, build func(settings.Config) *modules.Registry) loaded {
	cfg, err := readConfig(root)
	if err != nil {
		return loaded{root: root, err: err}
	}
	registry := build(cfg)
	if err := cfg.validate(); err != nil {
		return loaded{root: root, err: err}
	}
	return loaded{root: root, checks: registry.Checks(), hooks: registry.Hooks(), config: cfg}
}
