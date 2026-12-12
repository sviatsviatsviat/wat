package changelog

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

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

func isEntry(line string) bool {
	s := strings.TrimLeftFunc(line, unicode.IsSpace)
	if len(s) < 3 || !strings.ContainsRune("-*+", rune(s[0])) || s[1] != ' ' {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[2:])
	return !unicode.IsSpace(r)
}
