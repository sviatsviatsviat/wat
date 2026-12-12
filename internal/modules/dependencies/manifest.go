package dependencies

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type manifest struct {
	glob string
	keys []string
	line *regexp.Regexp
}

func (m manifest) gain(path, before, after string) string {
	was, ok := m.names(before)
	if !ok {
		return ""
	}
	now, ok := m.names(after)
	if !ok {
		return ""
	}
	var added []string
	for _, name := range now {
		if !slices.Contains(was, name) {
			added = append(added, name)
		}
	}
	if len(added) == 0 {
		return ""
	}
	return fmt.Sprintf("%s gains %s", path, strings.Join(added, ", "))
}

func (m manifest) names(text string) ([]string, bool) {
	var found []string
	if m.line != nil {
		for line := range strings.SplitSeq(text, "\n") {
			if g := m.line.FindStringSubmatch(line); len(g) > 1 && g[1] != "" {
				found = append(found, g[1])
			}
		}
	} else {
		var top map[string]json.RawMessage
		if err := json.Unmarshal([]byte(text), &top); err != nil || top == nil {
			return nil, false
		}
		for _, key := range m.keys {
			// A field that is missing or is not an object declares nothing.
			var deps map[string]json.RawMessage
			if json.Unmarshal(top[key], &deps) == nil {
				for name := range deps {
					found = append(found, name)
				}
			}
		}
	}
	slices.Sort(found)
	return slices.Compact(found), true
}
