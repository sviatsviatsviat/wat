package decisions

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	// codeSpan is a fenced code block or inline code, whose text is not
	// prose.
	codeSpan = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`")
	// marked is a part of a record that marks its content as code or as a
	// link target.
	marked = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`|\\]\\([^)]*\\)")
	// listItem is a bullet item with its indented continuation lines; its
	// first group is the item's text.
	listItem   = regexp.MustCompile(`(?m)^[*-] (.*(?:\n[ \t]+\S.*)*)`)
	subheading = regexp.MustCompile(`(?m)^### `)
	spaces     = regexp.MustCompile(`\s+`)
)

// prose returns markdown without its HTML comments, fenced code blocks and
// inline code.
func prose(markdown string) string {
	return codeSpan.ReplaceAllString(markdown, "")
}

// withoutComments returns markdown without its HTML comments.
func withoutComments(markdown string) string {
	return htmlComment.ReplaceAllString(markdown, "")
}

// collapsed returns text with each run of whitespace turned into one space
// and no whitespace at either end.
func collapsed(text string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
}

// sectionOf returns the text under the line that is heading, up to the next
// line that starts a section of its level ("## "). The bool is false when no
// line is heading, ignoring trailing whitespace.
func sectionOf(text, heading string) (string, bool) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimRightFunc(line, unicode.IsSpace) != heading {
			continue
		}
		rest := lines[i+1:]
		for j, next := range rest {
			if strings.HasPrefix(next, "## ") {
				rest = rest[:j]
				break
			}
		}
		return strings.Join(rest, "\n"), true
	}
	return "", false
}

// subsection is the text under one "### " heading.
type subsection struct {
	title string
	body  string
}

// subsectionsOf returns the "### " subsections of section in order. A title
// that repeats keeps the position of its first heading and the body of its
// last.
func subsectionsOf(section string) []subsection {
	var parts []subsection
	for _, part := range subheading.Split(section, -1)[1:] {
		title, body, _ := strings.Cut(part, "\n")
		title = strings.TrimSpace(title)
		found := false
		for i := range parts {
			if parts[i].title == title {
				parts[i].body = body
				found = true
			}
		}
		if !found {
			parts = append(parts, subsection{title: title, body: body})
		}
	}
	return parts
}

// listItems returns the items of the bullet lists in text, each with its
// wrapped lines joined by single spaces.
func listItems(text string) []string {
	var items []string
	for _, m := range listItem.FindAllStringSubmatch(text, -1) {
		items = append(items, collapsed(m[1]))
	}
	return items
}
