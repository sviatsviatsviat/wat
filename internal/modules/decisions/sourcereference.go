package decisions

import (
	"regexp"
	"slices"
	"strings"
)

// sourceExtensions are the extensions of the files a record must not name.
var sourceExtensions = []string{
	"js", "jsx", "ts", "tsx", "cjs", "mjs", "cts", "mts", "py", "go", "rs", "java", "kt", "cs", "rb", "php",
	"swift", "cpp", "hpp", "c", "h", "sh", "sql",
}

// technologyName is a bare file name that a technology is called by as often
// as a file, such as Node.js.
var technologyName = regexp.MustCompile(`^[\w-]+\.js$`)

// isWord reports whether b matches \w.
func isWord(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isWordOrDash reports whether b matches [\w-].
func isWordOrDash(b byte) bool { return isWord(b) || b == '-' }

// isPathChar reports whether b matches [\w@./-], a character of a file path
// in running text.
func isPathChar(b byte) bool { return isWordOrDash(b) || b == '@' || b == '.' || b == '/' }

// sourceReferences returns the distinct references to source code in text, in
// order of appearance: the source files and src/ paths that markers (code
// blocks, inline code and link targets) hold, then those in the rest of the
// text, except a bare Node.js-style name there.
func sourceReferences(text string) []string {
	var found []string
	for _, part := range marked.FindAllString(text, -1) {
		found = append(found, referencesIn(part)...)
	}
	for _, reference := range referencesIn(marked.ReplaceAllString(text, " ")) {
		if !technologyName.MatchString(reference) {
			found = append(found, reference)
		}
	}
	var distinct []string
	for _, reference := range found {
		if !slices.Contains(distinct, reference) {
			distinct = append(distinct, reference)
		}
	}
	return distinct
}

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

// sourceFileEnd returns where the source file reference that starts at
// text[start] ends, and false when none starts there. The reference is the
// longest run of path characters that ends in "." and a source extension
// whose end is a boundary.
func sourceFileEnd(text string, start int) (int, bool) {
	if !isPathChar(text[start]) {
		return 0, false
	}
	run := start
	for run < len(text) && isPathChar(text[run]) {
		run++
	}
	for dot := run - 1; dot > start; dot-- {
		if text[dot] != '.' || !isWordOrDash(text[dot-1]) {
			continue
		}
		ext := dot + 1
		for ext < len(text) && isWord(text[ext]) {
			ext++
		}
		if !slices.Contains(sourceExtensions, text[dot+1:ext]) {
			continue
		}
		if line := lineNumberEnd(text, ext); line > ext && endsReference(text, line) {
			return line, true
		}
		if endsReference(text, ext) {
			return ext, true
		}
	}
	return 0, false
}

// lineNumberEnd returns the end of the ":<digits>" at text[at], or at when
// there is none.
func lineNumberEnd(text string, at int) int {
	if at >= len(text) || text[at] != ':' {
		return at
	}
	end := at + 1
	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	if end == at+1 {
		return at
	}
	return end
}

// endsReference reports whether a reference may end at text[at]: no word
// character or "/" follows, and no "." followed by a word character.
func endsReference(text string, at int) bool {
	switch {
	case at >= len(text):
		return true
	case isWord(text[at]) || text[at] == '/':
		return false
	case text[at] == '.' && at+1 < len(text) && isWord(text[at+1]):
		return false
	}
	return true
}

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
