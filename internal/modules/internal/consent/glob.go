package consent

import (
	"path"
	"strings"
)

// GlobValid reports whether pattern is a glob that GlobMatch can use: every
// segment other than "**" is a valid path.Match pattern.
func GlobValid(pattern string) bool {
	for seg := range strings.SplitSeq(pattern, "/") {
		if seg == "**" {
			continue
		}
		// Matching against "" still reports a malformed pattern.
		if _, err := path.Match(seg, ""); err != nil {
			return false
		}
	}
	return true
}

// GlobMatch matches a root-relative slash path. A pattern without "/" matches
// base names; "**" matches any segments. Invalid patterns match nothing.
func GlobMatch(pattern, name string) bool {
	if !strings.Contains(pattern, "/") {
		ok, err := path.Match(pattern, path.Base(name))
		return err == nil && ok
	}
	return matchSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegments(pattern, name []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if matchSegments(pattern[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		if ok, err := path.Match(pattern[0], name[0]); err != nil || !ok {
			return false
		}
		pattern, name = pattern[1:], name[1:]
	}
	return len(name) == 0
}
