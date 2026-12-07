package decisions

import "strings"

// referencesIn returns the non-overlapping source references in text, left to
// right. RE2 has no lookaround, so the boundaries of the two forms are
// checked here:
//
//	[\w@./-]*[\w-]\.EXT(?::\d+)?(?![\w/]|\.\w)    a source file, with an optional line
//	(?<![\w-])src/(?:[\w./-]*[\w/-])?             a path into src/
//
// The first form is tried first at each position, and the longest candidate
// wins, as in a backtracking engine.
func referencesIn(text string) []string {
	var found []string
	for i := 0; i < len(text); {
		end, ok := sourceFileEnd(text, i)
		if !ok {
			end, ok = srcPathEnd(text, i)
		}
		if !ok {
			i++
			continue
		}
		found = append(found, text[i:end])
		i = end
	}
	return found
}

// isWord reports whether b matches \w.
func isWord(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isWordOrDash reports whether b matches [\w-].
func isWordOrDash(b byte) bool { return isWord(b) || b == '-' }

// srcPathEnd returns where the src/ path that starts at text[start] ends, and
// false when none starts there. The path may not follow a word character or
// "-", and does not end in ".".
func srcPathEnd(text string, start int) (int, bool) {
	if !strings.HasPrefix(text[start:], "src/") || start > 0 && isWordOrDash(text[start-1]) {
		return 0, false
	}
	first := start + len("src/")
	end := first
	for end < len(text) && (isWordOrDash(text[end]) || text[end] == '.' || text[end] == '/') {
		end++
	}
	for end > first && text[end-1] == '.' {
		end--
	}
	return end, true
}
