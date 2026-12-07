package dependencies

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// manifest is a compiled manifestEntry.
type manifest struct {
	glob string
	// keys holds the top-level JSON objects whose keys are dependencies; it is
	// empty when line is set.
	keys []string
	// line is nil when keys is set.
	line *regexp.Regexp
}

// gain returns why replacing the text before of the file at path with after
// adds a dependency, or "" when it adds none or when either text does not
// parse, which leaves the guard without an opinion.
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

// names returns the sorted, distinct dependency names the text of the file
// declares, and false when the text of a JSON manifest does not parse.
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
