package exemptions

import "slices"

// values returns the distinct values of text in order of appearance: its
// trimmed non-blank lines when lines is set, else its quoted strings.
func values(lines bool, text string) []string {
	var all []string
	if lines {
		all = slices.DeleteFunc(trimmedLines(text), func(l string) bool { return l == "" })
	} else {
		all = quoted(text)
	}
	var out []string
	for _, v := range all {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// quoted returns the strings between matching ", ' or ` quotes in text,
// without the quotes, in order. A string ends at the next quote of its kind
// that a backslash does not escape and cannot span lines; a quote that opens
// no such string is skipped. It is written by hand because the pattern
// that finds them in JavaScript uses a backreference, which RE2 lacks.
func quoted(text string) []string {
	var out []string
	for i := 0; i < len(text); i++ {
		q := text[i]
		if q != '"' && q != '\'' && q != '`' {
			continue
		}
		if end := closingQuote(text, i); end > 0 {
			out = append(out, text[i+1:end])
			i = end
		}
	}
	return out
}

// closingQuote returns the index of the quote that closes the one at open,
// or -1 when the line ends first.
func closingQuote(text string, open int) int {
	for j := open + 1; j < len(text); j++ {
		switch text[j] {
		case '\n':
			return -1
		case '\\':
			if j+1 < len(text) && text[j+1] != '\n' {
				j++
			}
		case text[open]:
			return j
		}
	}
	return -1
}
