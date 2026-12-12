package decisions

import "strings"

func referencesIn(text string) []string {
	// RE2 has no lookaround, so the boundaries of the two forms are checked by hand:
	//
	// 	[\w@./-]*[\w-]\.EXT(?::\d+)?(?![\w/]|\.\w)    a source file, with an optional line
	// 	(?<![\w-])src/(?:[\w./-]*[\w/-])?             a path into src/
	//
	// As in a backtracking engine, the first form is tried first at each position.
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

func isWord(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func isWordOrDash(b byte) bool { return isWord(b) || b == '-' }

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
