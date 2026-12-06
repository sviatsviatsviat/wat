package changelog

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// section is one "## " section of a changelog.
type section struct {
	// title is the heading text after "## ", trimmed.
	title string
	// line is the 1-based line number of the heading.
	line int
	// kinds are the trimmed texts of the section's "### " headings, in order.
	kinds []string
	// hasEntry reports whether the section lists a "- ", "* " or "+ " item.
	hasEntry bool
}

// parseSections returns the sections of a changelog in the order written. A
// line inside a code fence belongs to its section but is never a heading or
// an entry, so a changelog may show Markdown in an example. Lines before the
// first section are ignored.
func parseSections(markdown string) []section {
	var sections []section
	var fence string
	for i, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSuffix(line, "\r")
		marker := fenceMarker(line)
		fenced := fence != "" || marker != ""
		if fence == "" {
			fence = marker
		} else if strings.HasPrefix(marker, fence) {
			fence = ""
		}

		if !fenced && strings.HasPrefix(line, "## ") {
			sections = append(sections, section{title: strings.TrimSpace(line[3:]), line: i + 1})
			continue
		}
		if len(sections) == 0 || fenced {
			continue
		}
		current := &sections[len(sections)-1]
		if rest, ok := strings.CutPrefix(line, "### "); ok {
			current.kinds = append(current.kinds, strings.TrimSpace(rest))
		}
		if isEntry(line) {
			current.hasEntry = true
		}
	}
	return sections
}

// fenceMarker returns the run of three or more backticks or tildes that opens
// line after optional white space, or "" if line has none. Its length and
// character decide which later line closes the fence.
func fenceMarker(line string) string {
	s := strings.TrimLeftFunc(line, unicode.IsSpace)
	if s == "" || (s[0] != '`' && s[0] != '~') {
		return ""
	}
	run := len(s) - len(strings.TrimLeft(s, s[:1]))
	if run < 3 {
		return ""
	}
	return s[:run]
}

// isEntry reports whether line is a list item with text: a "-", "*" or "+",
// one space and a non-space character, after optional white space.
func isEntry(line string) bool {
	s := strings.TrimLeftFunc(line, unicode.IsSpace)
	if len(s) < 3 || !strings.ContainsRune("-*+", rune(s[0])) || s[1] != ' ' {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[2:])
	return !unicode.IsSpace(r)
}
