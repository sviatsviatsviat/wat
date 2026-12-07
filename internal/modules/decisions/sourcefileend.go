package decisions

import "slices"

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

// sourceExtensions are the extensions of the files a record must not name.
var sourceExtensions = []string{
	"js", "jsx", "ts", "tsx", "cjs", "mjs", "cts", "mts", "py", "go", "rs", "java", "kt", "cs", "rb", "php",
	"swift", "cpp", "hpp", "c", "h", "sh", "sql",
}

// isPathChar reports whether b matches [\w@./-], a character of a file path
// in running text.
func isPathChar(b byte) bool { return isWordOrDash(b) || b == '@' || b == '.' || b == '/' }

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
