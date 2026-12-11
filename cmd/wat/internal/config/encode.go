package config

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"
)

// encode returns the JSON object of the effective configuration of sources,
// indented by two spaces and ending with a newline, in order: each module as
// its enabled key, then its checks, each as its enabled key followed by the
// keys of the check's settings, then its hooks.
func encode(sources []*fileSource) ([]byte, error) {
	var modules []string
	for _, src := range sources {
		members := []string{member(enabledKey, strconv.FormatBool(src.enabled))}
		for _, c := range src.checks {
			check := []string{member(enabledKey, strconv.FormatBool(c.enabled))}
			if c.settings != nil {
				raw, err := json.Marshal(c.settings)
				if err != nil {
					return nil, fmt.Errorf("%s.%s: %w", src.name, c.name, err)
				}
				// raw is a compact object, so its keys are the text between
				// the braces, which joins the check's enabled key.
				if keys := string(raw[1 : len(raw)-1]); keys != "" {
					check = append(check, keys)
				}
			}
			members = append(members, member(c.name, object(check)))
		}
		if src.hooks != nil {
			raw, err := json.Marshal(src.hooks)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", src.name, hooksKey, err)
			}
			members = append(members, member(hooksKey, string(raw)))
		}
		modules = append(modules, member(src.name, object(members)))
	}
	out := jsontext.Value(object(modules))
	// Indent also rejects text that is not JSON, such as a key that
	// strconv.Quote escaped the Go way.
	if err := out.Indent(jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// member returns the object member of key, the name of a module, check or
// key that wat declares, and value, which is JSON text.
func member(key, value string) string {
	return fmt.Sprintf("%s:%s", strconv.Quote(key), value)
}

// object returns the JSON object of members.
func object(members []string) string {
	return fmt.Sprintf("{%s}", strings.Join(members, ","))
}
